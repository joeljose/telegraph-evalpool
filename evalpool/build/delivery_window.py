#!/usr/bin/env python3
"""Build evalpool/out/DELIVERY_WINDOW_VERIFY_GENERAL.jsonl from the hand-written cases below.

    toolchain/run python3 -I evalpool/build/delivery_window.py           # write the file
    toolchain/run python3 -I evalpool/build/delivery_window.py --report  # counts and similarity
    toolchain/mlrun python -I evalpool/build/delivery_window.py --fit    # 512-token fit

Every case is an invented dispatch or carrier record. Company names, people, ids and
times are made up. Where a quoted USPS rule decides the answer, the row carries that
page as source_url. Each case: (error kind, source key or None, prompt, chosen, rejected).
The error kind names the mistake in the rejected answer; it is not written to the file.
"""
import difflib
import json
import re
import sys
import unicodedata
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "evalpool" / "out" / "DELIVERY_WINDOW_VERIFY_GENERAL.jsonl"
INTENT = "DELIVERY_WINDOW_VERIFY_GENERAL"
SRC = {
    "usps_extra": "https://www.usps.com/ship/insurance-extra-services.htm",
    "usps_compare": "https://www.usps.com/ship/mail-shipping-services.htm",
    "usps_pme": "https://www.usps.com/ship/priority-mail-express.htm",
}

CASES = []
CASES += [
("reschedule_ignored", None,
"""My sofa delivery from Brightvale Furniture keeps showing two different times. This is the order history the app gives me:

Order HX-40211, 1 item (3-seat sofa, two-person crew)
2026-10-30 10:04 booked: Mon 2026-11-09, 08:00-12:00 America/New_York
2026-11-06 14:12 customer change: Tue 2026-11-10, 13:00-17:00 America/New_York, status CONFIRMED by dispatch
2026-11-10 07:41 route published: truck BV-3, stop 6 of 11, ETA 14:35

Which window has Brightvale actually committed to?""",
"""The committed window is Tuesday 2026-11-10, 13:00 to 17:00 Eastern time (EST). Your change on 2026-11-06 was confirmed by dispatch, and that change replaces the slot booked at checkout. The 14:35 ETA for stop 6 sits inside that window, but it is an estimate, not the promise.""",
"""The committed window is Monday 2026-11-09, 08:00 to 12:00 Eastern time (EST). That is the slot booked at checkout on 2026-10-30 at 10:04, and it stays the confirmed appointment of record. The 14:35 ETA for stop 6 on the 10th is an estimate, not the promise, so it does not move it."""),

("reschedule_overread", None,
"""Fernhill Market grocery order 88-1172, London. Slot history from the account page:

slot_booked      Sat 14 Nov 2026 18:00-19:00 (Europe/London)
change_request   Fri 13 Nov 2026 21:40, requested Sun 15 Nov 10:00-11:00
change_result    REJECTED_NO_CAPACITY, 21:41
driver_assigned  Sat 14 Nov 2026 16:02, van FM-17

I asked to move it. Which slot is booked now?""",
"""Your slot is still Saturday 14 November 2026, 18:00 to 19:00 GMT. The request to move to Sunday morning was rejected one minute later for lack of capacity, so the first booking stands. The van assigned on Saturday afternoon confirms the order is going out that evening.""",
"""Your slot is Sunday 15 November 2026, 10:00 to 11:00 GMT. Your change request at 21:40 on Friday replaced the Saturday booking, and the capacity note at 21:41 flags a busy shift. Van FM-17, assigned at 16:02 on Saturday, is for route planning, so the order goes out on Sunday morning."""),

("eta_as_window", None,
"""Corran Appliances, route R-22, 2026-11-18. Dispatch view for my washer install:

stop 7  | order CA-55190 | appointment 12:00-16:00 CST | service: install + haul-away
driver app ETA 11:20 (updated 09:55)
note: crew may call ahead if running early

Is my committed appointment 11:20, or something else?""",
"""Your committed appointment is 12:00 to 16:00 CST on 2026-11-18. The 11:20 time is a live ETA from the driver app, and ETAs move through the day while the appointment is the promise. The call-ahead note means an early arrival needs your agreement; it does not change the booking.""",
"""Your committed appointment is 11:20 CST on 2026-11-18, about 40 minutes ahead of the original window. The 09:55 update from the driver app is the newest dispatch time, and it supersedes the 12:00 to 16:00 window. The call-ahead note means the crew will ring you before arriving at 11:20, so be home by then."""),

("timezone", None,
"""Webhook my home automation received from the courier Northvale Parcel:

{"shipment":"NWP-7730194","stop_seq":14,"committed_window":{"start":"2026-11-12T19:00:00Z","end":"2026-11-12T21:00:00Z"},"recipient_tz":"America/Los_Angeles","signature":"NONE"}

I want the porch light to turn on during the delivery window. What local window should it use?""",
"""Use 11:00 to 13:00 PST on 2026-11-12. The window in the webhook is in UTC (the Z suffix), and Los Angeles is UTC-8 in November once daylight time ended on 2026-11-01. No signature is needed, so nobody has to be home for it.""",
"""Use 19:00 to 21:00 PST on 2026-11-12. The webhook gives 19:00 to 21:00 with your recipient time zone attached, so those hours are local to Los Angeles. No signature is needed, so nobody has to be home for it."""),

("dst", None,
"""Pallet delivery to my workshop. Carrier record from Hollis Freight, Chicago terminal:

PRO 6620-1187
Appointment: 2026-11-02, 07:00-09:00 local (America/Chicago)
Booked on 2026-10-26, booking screen showed 12:00-14:00 UTC (CDT, UTC-5)
Liftgate: yes. Signature: consignee, any adult.

The booking was done before the clocks changed. What is the local window on the day?""",
"""The window is 07:00 to 09:00 CST on Monday 2026-11-02. The appointment is kept in local time, and the UTC figures were only what the screen showed under daylight time on 2026-10-26. Since the change on 2026-11-01 the same local window is 13:00 to 15:00 UTC.""",
"""The window is 06:00 to 08:00 CST on Monday 2026-11-02. The booking was fixed at 12:00 to 14:00 UTC under daylight time, and Chicago goes from UTC-5 to UTC-6 on 2026-11-01. The same UTC slot therefore lands one hour earlier on the local clock."""),

("signature_threshold_ignored", None,
"""Order from Kestrel Audio, shipped with Larkspur Courier. My order page shows:

Order KA-20931: 1 x studio monitor pair, declared value $1,240.00
Service: Larkspur Ground, delivery date 2026-11-16, window 09:00-18:00 ET
Larkspur service rule: declared value over $750 requires a direct signature at the door; no release, no safe place.

I signed a delivery release last month. Will someone still have to sign for it?""",
"""Someone has to sign for it on 2026-11-16 between 09:00 and 18:00 ET. The declared value of $1,240.00 is over Larkspur's $750 line, and that rule says direct signature with no release. Your earlier release does not cover a parcel above the line.""",
"""Nobody has to sign for it on 2026-11-16 between 09:00 and 18:00 ET. Your signed release from last month tells Larkspur to leave parcels at the door, and Larkspur holds it for later orders. The $750 rule covers the declared value of $1,240.00 only if no release is held."""),

("signature_overclaimed", None,
"""Larkspur Courier tracking for parcel LC-9917-4402, sender Pinebrook Tea:

declared value: $86.00
service: Larkspur Ground, window Thu 2026-11-19 10:00-14:00 ET
rule: declared value over $750 requires direct signature; under $750 the driver may leave at door
delivery instruction on file: none

Do I need to be home to sign?""",
"""You do not need to be home on Thursday 2026-11-19. The declared value is $86.00, well under Larkspur's $750 line, so the driver may leave it at the door during the 10:00 to 14:00 ET window. Nothing on file asks for a signature.""",
"""You do need to be home on Thursday 2026-11-19. Larkspur Ground with no delivery instruction defaults to a signature, so the driver needs someone during the 10:00 to 14:00 ET window. The $750 line only matters for the type of signature."""),

("adult_signature_ignored", "usps_extra",
"""A package of prescription eye drops is coming by USPS to my parents' house. The shipping notice from Dovetail Pharmacy says:

Mail class: Priority Mail
Extra service: Adult Signature Required
Expected delivery: 2026-11-20

USPS describes that service as: "This service requires the signature of an adult age 21 or over at the recipient's address."

I'll be out and only my 19-year-old brother will be home. Does someone older have to sign for it?""",
"""Yes, someone older has to sign for it, since your brother is 19. Adult Signature Required needs a signer aged 21 or over at the address, and he is under that age. Someone 21 or older must be home on 2026-11-20, or the item will need to be picked up or redelivered.""",
"""No, your brother can sign for it, since he is 19. Adult Signature Required needs a signer aged 18 or over at the address, and he is above that age. Your brother needs to be home on 2026-11-20 with ID, or the item will need to be picked up or redelivered."""),

("other_stop", None,
"""Route manifest Tamsin Florists, van 2, Sat 2026-11-21 (Europe/Dublin):

seq | order  | recipient     | slot          | notes
3   | TF-118 | O. Kearney    | 10:00-11:00   | leave with neighbour ok
4   | TF-121 | R. Byrne      | 11:30-12:30   | ring first
5   | TF-124 | M. Doherty    | 13:00-14:00   | card attached

I'm M. Doherty. What slot did they commit for my flowers?""",
"""Your slot is 13:00 to 14:00 Irish time (GMT) on Saturday 2026-11-21. You are stop 5, order TF-124, the one with the card attached. Stops 3 and 4 come before you, at 10:00 and 11:30.""",
"""Your slot is 11:30 to 12:30 Irish time (GMT) on Saturday 2026-11-21. You are stop 4, order TF-121, the one marked ring first. Stops 3 and 5 sit either side of you, at 10:00 and 13:00."""),

("clock_12_24", None,
"""Text from my mattress delivery service, Dunmore Sleep:

"Hi Priya, your order DS-4410 is booked for Wed 25 Nov. Your 2-hour window is 1-3 (we use the 24h clock in the app: 13:00-15:00 AEDT). Reply 1 to confirm."

The app shows 13:00-15:00 too. Is that early morning or afternoon?""",
"""It is the afternoon, 13:00 to 15:00 AEDT (1 pm to 3 pm) on Wednesday 25 November 2026. The text writes it as 1-3 and then gives the 24-hour form, and the app agrees. Nothing in the message points to a morning slot.""",
"""It is the early morning, 01:00 to 03:00 AEDT on Wednesday 25 November 2026. The text writes it as 1-3, and in 24-hour apps the bare 1 means 01:00. The 13:00 to 15:00 form is the reply code format, not a second slot."""),

("cutoff", None,
"""Shop policy from Marrow & Pine (kitchenware), copied from the checkout page:

"Next-day delivery: order by 14:00 UK time Monday to Thursday for delivery the next working day, 08:00-18:00. Orders after 14:00 ship the following working day."

My order MP-30087 was placed Tuesday 2026-11-24 at 15:20 GMT, next-day option paid. Which delivery day is committed?""",
"""The committed day is Thursday 2026-11-26, between 08:00 and 18:00 UK time. The order came in at 15:20, after the 14:00 cutoff, so it ships Wednesday and arrives the working day after. Wednesday would only have applied to an order placed by 14:00 on Tuesday.""",
"""The committed day is Wednesday 2026-11-25, between 08:00 and 18:00 UK time. The order came in on Tuesday at 15:20 with next-day paid, so it arrives the next working day. Thursday would only apply if the order had been placed after 14:00 on Wednesday."""),

("holiday_business_day", None,
"""Ordered a desk chair from Orrin Office Supply on Wednesday 2026-11-25. Confirmation email:

Ship date: Wed 2026-11-25
Service: Orrin Standard, 2 business days in transit, Monday to Friday, carrier closed on US federal holidays
Promised by: see your tracking page

Tracking page is blank. What delivery date is committed?""",
"""The committed date is Monday 2026-11-30. Two business days from Wednesday skip Thursday 2026-11-26, which is Thanksgiving, and the weekend. Friday 2026-11-27 is the first transit day and Monday 2026-11-30 is the second.""",
"""The committed date is Friday 2026-11-27. Two business days from Wednesday are Thursday 2026-11-26 and Friday 2026-11-27, both weekdays. Thanksgiving does not stop a parcel that is moving through the network."""),

("reschedule_ignored", None,
"""Ottoline Home Services, technician visit for boiler service. Work order WO-11873.

09 Nov 2026 original visit: Thu 12 Nov, AM slot (08:00-12:00 GMT)
10 Nov 2026 rebook by Ottoline (engineer sick): Fri 13 Nov, PM slot (12:00-17:00 GMT), customer accepted by email
12 Nov 2026 07:30 reminder SMS sent: "Your engineer visit is today"

The reminder came on Thursday morning. When is the visit?""",
"""The visit is Friday 13 November 2026, 12:00 to 17:00 GMT. Ottoline rebooked it on 10 November and you accepted by email, so the Thursday morning slot was released. The Thursday reminder looks like a message held over from the first booking.""",
"""The visit is Thursday 12 November 2026, 08:00 to 12:00 GMT. The reminder on Thursday morning is the latest message, and it says the engineer is coming that day. The Friday afternoon rebook from 10 November looks like a step that was later reversed."""),

("eta_as_window", None,
"""Courier Halden Express, consignment HE-002817, Berlin.

Zustellfenster (committed): 2026-11-23, 14:00-16:00 CET
Live tracking 13:05: "Ihr Paket kommt in ca. 25 Min" (about 25 minutes)
Recipient note: Hinterhof, 2. OG

I'm out from 13:15 to 13:55 and home after that. Will I be out during the committed window?""",
"""No, you will be home for the whole committed window, which is 14:00 to 16:00 CET on 2026-11-23. The 13:05 message is a live estimate putting the driver at about 13:30, ahead of the window. If the driver comes while you are out, they are early, and you can ask them to come back within the booked two hours.""",
"""Yes, you will be out during the committed window, which is about 13:30 CET on 2026-11-23. The 13:05 message updates the booking to roughly 25 minutes later, and Halden treats that time as the new commitment. If the driver comes while you are out, you miss the window, and the driver can log a failed attempt."""),

("timezone", None,
"""Order from Sundale Outdoors in Denver, shipping to me in Phoenix. The dispatch record:

order SD-61740 | origin tz America/Denver | destination tz America/Phoenix
committed window (origin local): 2026-11-17 10:00-12:00 MST
carrier: Redcliff Local Freight, stop 3

Arizona doesn't do daylight saving. What is that window on my clock in Phoenix?""",
"""On your clock it is 10:00 to 12:00 on 2026-11-17. In November, once daylight time has ended, Denver is on MST at UTC-7, and Phoenix stays on MST through the year, so the two cities show the same time. The window needs no shift.""",
"""On your clock it is 09:00 to 11:00 on 2026-11-17. Denver uses daylight saving and Phoenix does not, so the two cities sit one hour apart on the clock. The window shifts back an hour for Arizona."""),

("dst", None,
"""Lunt & Fairweather, Munich, white-glove delivery. Booking confirmation dated 2026-10-20:

Liefertermin: Mo 2026-10-26, 09:00-11:00 (Europe/Berlin)
Stored in system as: 2026-10-26T08:00Z to 2026-10-26T10:00Z
Note: system stores UTC; customer-facing time is converted at send time

Clocks changed on 25 October. What local window is committed for Monday?""",
"""The committed window is 09:00 to 11:00 CET on Monday 2026-10-26. The 08:00Z to 10:00Z in the system converts with CET at UTC+1, which is in force after 25 October, and gives 09:00 to 11:00. The confirmation shows the same hours.""",
"""The committed window is 10:00 to 12:00 CET on Monday 2026-10-26. The booking was made on 20 October under CEST at UTC+2, and 08:00Z to 10:00Z gives 10:00 to 12:00 under that offset. The confirmation's time was converted ahead of the change."""),

("signature_threshold_ignored", None,
"""Gift sent through Mirrin Jewellers, UK. Their delivery policy and the parcel record:

Policy: Orders under £150 go Tracked 48, no signature. Orders £150 and over go Signed For, signature on delivery, next working day.
Parcel MJ-5521: bracelet, order total £185.00, dispatched Mon 30 Nov 2026

My sister won't be home. Will they need a signature, and on which day?""",
"""Yes, a signature is needed, on Tuesday 1 December 2026. The order total of £185.00 is over the £150 line, so it goes Signed For on the next working day after Monday's dispatch. If nobody is in, the driver cannot leave it.""",
"""No, a signature is not needed, on Tuesday 1 December 2026. The bracelet costs less than £150 on its own, so it goes Tracked 48 without a signature after Monday's dispatch. If nobody is in, the driver can leave it."""),

("adult_overclaimed", None,
"""Halcourt Wines club shipment. The order record:

Order HW-7781: 6 bottles sparkling grape juice (non-alcoholic), 1 corkscrew
Carrier: Brennock Parcel, delivery 2026-11-27, 12:00-17:00 PT
Brennock rule: any shipment containing alcoholic beverages requires an adult signature (21+). Other items: no signature.

Do I need to be there with ID?""",
"""You do not need to be there with ID. The shipment holds non-alcoholic grape juice and a corkscrew, and Brennock's adult signature rule only covers alcoholic beverages. It can be left on 2026-11-27 between 12:00 and 17:00 PT.""",
"""You do need to be there with ID. The shipment is from a wine club and holds six bottles, so Brennock's adult signature rule applies at the door. Someone 21 or over must sign on 2026-11-27 between 12:00 and 17:00 PT."""),

("other_stop", None,
"""Route sheet, Calloway Plumbing Supply, driver Tomas, Thu 2026-11-19, times America/Toronto:

Stop 1  0830-0930  Grant Renovations (order 4471)  dock door B
Stop 2  0945-1045  N. Ferreira, 22 Ashdale Ave (order 4479)  signature required
Stop 3  1100-1200  Ashdale Condos (order 4482)  concierge accepts

I'm N. Ferreira. What window do I have and do I need to sign?""",
"""You have 09:45 to 10:45 EST on Thursday 2026-11-19, and yes, you need to sign. You are stop 2, order 4479 at 22 Ashdale Ave, and that line carries the signature flag. The concierge note belongs to the condo stop after you.""",
"""You have 11:00 to 12:00 EST on Thursday 2026-11-19, and no, you do not need to sign. You are stop 3, order 4482 on Ashdale Ave, and that line carries the concierge note. The signature flag belongs to the stop before you."""),
]

CASES += [
("eta_as_window", "usps_compare",
"""Sent contract papers by USPS Priority Mail Express from Tulsa to Omaha. My receipt and the tracking page:

Receipt: Priority Mail Express, scheduled delivery Thu 11/12/2026 by 6:00 PM, money-back guarantee
Tracking 11/12 08:10: "Out for delivery. Expected delivery by 9:00pm"

USPS's comparison page lists Priority Mail Express as "1-3 Day Guarantee by 6 PM".

What time is actually guaranteed for delivery?""",
"""The guarantee is delivery by 6:00 PM local time on Thursday 2026-11-12. That is the scheduled time on your receipt, and it matches USPS's "by 6 PM" promise for Priority Mail Express. The 9:00 pm line in tracking is an expected time, and a delivery after 6:00 PM would miss the guarantee.""",
"""The guarantee is delivery by 9:00 PM local time on Thursday 2026-11-12. That is the newest time in tracking, and the 08:10 out-for-delivery scan updates what your receipt showed. The 6:00 PM line on your receipt is the usual target, and a delivery by 9:00 PM would still meet the guarantee."""),

("eta_as_window", "usps_compare",
"""I'm automating order notices for my small shop. One parcel went USPS Priority Mail. Label data:

service: Priority Mail, expected delivery 2026-11-18, mailed 2026-11-16 from 30301
USPS comparison page footnote for Priority Mail: "The expected delivery date does not come with a money-back guarantee."

Should my notice present 2026-11-18 as an expected date rather than a committed one?""",
"""Yes, the notice should call 2026-11-18 an expected date, not a commitment. USPS gives Priority Mail an expected delivery date and says outright that it does not come with a money-back guarantee. Put the is_estimate flag on and word it as "expected by 2026-11-18".""",
"""No, the notice can call 2026-11-18 a committed delivery date, not an estimate. USPS prints the expected delivery date on the Priority Mail label, and the footnote only says there is no refund if it slips. Put the is_estimate flag off and word it as "arrives on 2026-11-18"."""),

("holiday_business_day", "usps_pme",
"""USPS Priority Mail Express receipt for a birthday parcel I mailed on Friday 2026-11-27:

Scheduled Delivery Day: Sun 11/29/2026, 6:00 PM
Sunday/Holiday Premium Fee: $12.50 (paid)

The Priority Mail Express page says: "Sunday and holiday delivery available in many major markets for an additional fee".

Post offices are closed Sunday. Which day is the delivery committed for?""",
"""The delivery is committed for Sunday 2026-11-29, by 6:00 PM. You paid the Sunday premium, and USPS offers Sunday delivery for Priority Mail Express in many markets for that fee. The receipt prints Sunday as the scheduled day, so a closed counter does not push it to Monday.""",
"""The delivery is committed for Monday 2026-11-30, by 6:00 PM. Sunday 11/29 is not a delivery day if post offices are closed, so the receipt date rolls to the next day USPS runs. The $12.50 premium buys faster sorting, and your receipt shows Sunday because label printers use calendar days."""),

("signature_overclaimed", "usps_pme",
"""My Priority Mail Express label from the USPS website:

Mail class: Priority Mail Express, scheduled delivery 2026-12-03 by 6:00 PM
Signature requested at purchase: No
Delivery instruction: leave in mailbox or at door

USPS's Priority Mail Express page says the "Price includes proof of delivery signature record (if requested at time of purchase)".

The recipient works days. Will the carrier need someone to sign on 2026-12-03?""",
"""No, nobody needs to sign on 2026-12-03. The signature record comes with Priority Mail Express only when it is asked for at purchase, and your label says it was not. With the leave-at-door instruction, the carrier can complete delivery by 6:00 PM without a signer.""",
"""Yes, someone needs to sign on 2026-12-03. The proof of delivery signature is part of the Priority Mail Express price, so the carrier collects it on every delivery. With nobody home to sign, the carrier leaves a notice instead of completing delivery by 6:00 PM."""),

("adult_signature_ignored", "usps_extra",
"""Collector coin sent to me by Ashby Numismatics via USPS. Their shipping note:

Mail class: Priority Mail
Extra service: Adult Signature Restricted Delivery, addressed to Rhea Vantongeren
Expected delivery: 2026-12-02

USPS describes the service: "your item is delivered only after the addressee or their authorized agent verifies their identity, proves that they're 21 years of age or older, and signs for it."

My husband (45) will be home and I won't. Can he sign?""",
"""Not unless he is made your authorized agent first. Restricted delivery means only the addressee, Rhea Vantongeren, or an agent she has authorized can sign, and being an adult at the address is not enough. Otherwise he cannot sign, and someone with that standing must show ID and sign on 2026-12-02.""",
"""Yes, your husband can sign as long as he shows ID first. Adult signature delivery means anyone aged 21 or over at the address can sign, and being an adult who lives at the address is enough. At 45 your husband meets the age line, so he can show ID and sign on 2026-12-02."""),

("reschedule_ignored", None,
"""Kerrigan Movers, job KM-0934, apartment move. Messages in the customer portal:

Oct 28: Move booked Sat Nov 28, crew arrival window 8:00-10:00 AM PST
Nov 20: You requested arrival 12:00-2:00 PM PST on Sat Nov 28. Status: approved, crew reassigned to team C.
Nov 27: Team C dispatch notes: truck loaded, first job of the day at 7:00 AM elsewhere

What arrival window is the crew committed to on Saturday?""",
"""The crew is committed to arrive between 12:00 and 2:00 PM PST on Saturday 2026-11-28. Your request on November 20 was approved and the job moved to team C. Team C starting another job at 7:00 AM fits a noon arrival at yours.""",
"""The crew is committed to arrive between 8:00 and 10:00 AM PST on Saturday 2026-11-28. That is the window booked on October 28, and the team change on November 20 was about staffing. Team C starting its day at 7:00 AM fits an early arrival at yours."""),

("reschedule_overread", None,
"""Quillon Electronics TV delivery, order QE-88213. Status timeline from their tracking site:

Nov 30 09:12  Delivery booked: Thu Dec 03, 10:00-14:00 (Europe/Amsterdam)
Dec 01 18:44  Reschedule requested by customer: Fri Dec 04, 08:00-12:00
Dec 01 18:44  Awaiting confirmation from carrier
Dec 02 20:15  Route planned: Thu Dec 03, stop 9, ETA 12:10

Did my reschedule go through? Which window is committed?""",
"""It did not go through: the committed window is Thursday 3 December 2026, 10:00 to 14:00 CET. The Friday request did not get past awaiting confirmation, and the carrier then planned your stop for Thursday. The 12:10 ETA sits inside the Thursday window.""",
"""It did go through: the committed window is Friday 4 December 2026, 08:00 to 12:00 CET. The Friday request was logged on 1 December at 18:44, and that replaces the confirmed Thursday booking. The 12:10 ETA on Thursday is on a route plan that has not caught up."""),

("eta_as_window", None,
"""Saltreed Pharmacy home delivery, order RX-31058, Charleston SC. App screen:

Your delivery window: Mon 2026-11-23, 4:00-6:00 PM ET (chosen at checkout)
Driver Jalen is 3 stops away. Estimated arrival 3:40 PM.
Cold-chain item: someone must be present to receive.

My automation set a reminder for 3:40 PM. Is that the committed time?""",
"""The committed time is the window, 4:00 to 6:00 PM ET on Monday 2026-11-23. The 3:40 PM time is the app's live estimate with the driver three stops out, and it will keep changing. Keep the reminder if you like, but someone must be present for the whole 4:00 to 6:00 window because of the cold-chain item.""",
"""The committed time is the estimate, 3:40 PM ET on Monday 2026-11-23. With the driver 3 stops out, the app has fixed your arrival, and the 4:00 to 6:00 window is the earlier plan. Keep the reminder as it is, and someone must be present at 3:40 because of the cold-chain item."""),

("timezone", None,
"""Order SKU-delivery record forwarded from Brask Outdoor (warehouse in Reno), to my address in Boise, Idaho:

order BO-55102
promised window: 2026-11-30 13:00-17:00 PT (warehouse time)
destination: Boise, ID 83702 (America/Boise)

What is the window in my local time?""",
"""In Boise it is 14:00 to 18:00 MST on 2026-11-30. The promise is written in Pacific time, and Boise is on Mountain time, one hour ahead of Reno. Both are on standard time on that date, so the gap is exactly one hour.""",
"""In Boise it is 12:00 to 16:00 MST on 2026-11-30. The promise is written in Pacific time, and Boise is on Mountain time, one hour behind Reno. Both are on standard time on that date, so the gap is exactly one hour."""),

("clock_12_24", None,
"""Booking email from Pellmore Kitchens about my worktop fitting:

"Appointment confirmed: Friday 4 December 2026. Arrival slot: 07.30-09.30. Fitters need 4 hours. Please clear the worktops by the evening before."

My partner reads 07.30 as half past seven at night. Is it actually the morning?""",
"""Yes, the slot is in the morning, 07:30 to 09:30 GMT on Friday 4 December 2026. British 07.30 with a dot is the 24-hour clock, and half seven at night would be written 19.30. Clearing the worktops the evening before fits a morning start.""",
"""No, the slot is in the evening, 19:30 to 21:30 GMT on Friday 4 December 2026. British 07.30 with a dot is the 12-hour clock, and the morning would be written 07.30 am. Clearing the worktops the evening before fits a late start."""),

("cutoff", None,
"""Return pickup scheduled through Harlow Couriers for a jacket I'm sending back to Yarrow & Finch:

Pickup booked: 2026-12-07 (Mon) at 11:05 ET
Harlow rule: pickups booked before 12:00 noon ET are collected the same business day, 13:00-18:00. Pickups booked at or after noon are collected the next business day, 13:00-18:00.

When is the pickup committed?""",
"""The pickup is committed for Monday 2026-12-07, 13:00 to 18:00 ET. You booked at 11:05, before Harlow's noon cutoff, so it is collected the same business day. A booking after noon would have pushed it to Tuesday.""",
"""The pickup is committed for Tuesday 2026-12-08, 13:00 to 18:00 ET. You booked on Monday at 11:05, and Harlow collects on the business day after any booking, 13:00 to 18:00. A booking by 12:00 would only speed up sorting, not collection."""),

("holiday_business_day", None,
"""Bookbinding kit from Selwyn Crafts, London to Leeds, tracked service run by their courier Fennick:

Dispatched: Thu 24 Dec 2026, 15:00
Service: delivery in 2 working days. Working days are Monday to Friday excluding England bank holidays.
Bank holidays in this period: Fri 25 Dec (Christmas Day), Mon 28 Dec (Boxing Day substitute)

What delivery date does the service commit to?""",
"""The committed date is Wednesday 30 December 2026. Christmas Day, the weekend and the Monday substitute for Boxing Day are all non-working days. Tuesday 29 December is the first working day after dispatch and Wednesday 30 December the second.""",
"""The committed date is Tuesday 29 December 2026. Christmas Day and the weekend are non-working days, and Boxing Day itself fell on the Saturday. Monday 28 December is the first working day after dispatch and Tuesday 29 December the second."""),

("other_stop", None,
"""Driver handover note, Gilchrist Linen Service, Wed 2026-12-09, Edinburgh (GMT). Recipient asked by chat which slot is theirs.

07:00-09:00  Hotel Ardmore (acct 2201), signed for by night porter
09:00-11:00  The Bramble Cafe (acct 2214), key safe code on file
11:00-13:00  Leith Physio (acct 2230), signed for at reception

Chat message: This is The Bramble Cafe, account 2214. When do we get our linen, and does someone have to sign?""",
"""Your slot is 09:00 to 11:00 GMT on Wednesday 2026-12-09, and no, nobody signs, as the key safe is used. Account 2214 is the second line of the note, the one with the key safe code. The reception signature belongs to the physio clinic in the 11:00 slot.""",
"""Your slot is 11:00 to 13:00 GMT on Wednesday 2026-12-09, and yes, someone signs at reception. Account 2214 is the third line of the note, the one marked signed for at reception. The key safe note belongs to the stop in the 09:00 slot."""),

("signature_threshold_ignored", None,
"""Drone purchase from Altamira Hobbies, shipped by Corvet Parcel. Order page:

Order AH-60011, subtotal $612.00, shipping insurance declared at $612.00
Corvet policy: shipments insured above $500 require a signature from someone at the address. Up to $500, delivery to a safe place is allowed.
Your preference on file: leave at front door
Delivery: Tue 2026-12-01, 08:00-20:00 local

Will someone at the address have to sign for it?""",
"""Someone at the address has to sign on Tuesday 2026-12-01. The parcel is insured at $612.00, which is above Corvet's $500 line, so a signature is needed between 08:00 and 20:00. Your leave-at-door preference only applies to parcels up to $500.""",
"""Nobody at the address has to sign on Tuesday 2026-12-01. Your preference tells Corvet to use the front door, and a preference set by the recipient overrides the default between 08:00 and 20:00. The $500 line for a $612.00 parcel only applies if no preference is set."""),

("signature_overclaimed", None,
"""Pendrell Cycles, Vancouver. Delivery record for a set of bike lights:

order GC-4021, value CAD 74.00
carrier: Seabright Courier, window 2026-11-24, 10:00-14:00 PT
Seabright rule: signature required for parcels valued over CAD 300 or marked fragile
parcel flags: none

The tracking page shows a pen icon next to the order. Do I need to sign?""",
"""You do not need to sign. The parcel is worth CAD 74.00, well under Seabright's CAD 300 line, and it carries no fragile flag, so both triggers fail on 2026-11-24. A pen icon on a tracking page is not one of the rule's conditions.""",
"""You do need to sign. A pen icon on Seabright's tracking page marks a signature flag, and it overrides its value check on 2026-11-24. Your parcel is worth CAD 74.00, but CAD 300 is just the default for unmarked parcels."""),

("adult_signature_ignored", None,
"""Cellar door order from Mossgiel Estate winery, shipped within California with carrier Ravensworth Express:

Order ME-2213: 3 x Pinot Noir 750ml, gift message included
Ravensworth rule: alcoholic beverages require an adult signature, recipient 21+ with valid photo ID. Cannot be left unattended or signed for by a minor.
Delivery: Sat 2026-12-12, 09:00-13:00 PT
Recipient instructions: "leave with doorman if out"

Can the doorman take it?""",
"""Only if the doorman is 21 or over and shows valid photo ID on Saturday 2026-12-12. The parcel holds wine, so Ravensworth requires an adult signature, and the leave-with-doorman note cannot replace it. If no adult with ID is there between 09:00 and 13:00, the parcel goes back to the depot.""",
"""Yes, the doorman can take it on Saturday 2026-12-12 without further checks. The parcel holds wine, but the recipient's instruction to leave it with the doorman works as the adult release Ravensworth asks for. If the doorman is busy between 09:00 and 13:00, the driver can wait or come back."""),

("adult_overclaimed", None,
"""Order from Fenwright Brewing's online shop, shipped by Ravensworth Express:

Order FB-1190: 2 x branded pint glasses, 1 x hoodie (size M)
Ravensworth rule: alcoholic beverages require an adult signature, recipient 21+ with valid photo ID. All other items: standard delivery, no signature.
Delivery: Thu 2026-12-10, 09:00-17:00 PT

It's from a brewery. Does someone over 21 have to sign?""",
"""Nobody over 21 has to sign. The order is two glasses and a hoodie, with no alcoholic beverage in it, so Ravensworth's adult signature rule does not apply. It goes as standard delivery on Thursday 2026-12-10 between 09:00 and 17:00 PT.""",
"""Someone over 21 does have to sign. Order FB-1190 is a brewery shop order, and Ravensworth applies its 21+ rule to all shipments by licensed alcohol sellers. It goes as adult delivery on Thursday 2026-12-10 between 09:00 and 17:00 PT."""),

("dst", None,
"""Grenmore Farm Supply delivery of a hay feeder to a farm near Albany NY. Dispatcher's booking, created Fri 2026-10-30:

window: Mon 2026-11-02, 12:00-16:00 UTC
dispatcher note: "that's 8 to noon your time"
customer app (synced 2026-11-02 06:00): shows 7:00 AM - 11:00 AM EST
Grenmore terms: the window in the booking record is binding; dispatcher notes are informal

Which local window is the farm actually committed to?""",
"""The committed window is 7:00 to 11:00 AM EST on Monday 2026-11-02. The booking is stored as 12:00 to 16:00 UTC, and New York is UTC-5 once daylight time ended on 2026-11-01. The dispatcher's "8 to noon" used the daylight offset in force when the note was written on 2026-10-30.""",
"""The committed window is 8:00 AM to noon EST on Monday 2026-11-02. The dispatcher wrote the local hours when booking 12:00 to 16:00 UTC, and New York's local time is what the farm was told on 2026-10-30. The app's 7:00 to 11:00 AM shift is a display bug from the clock change on 2026-11-01."""),

("cutoff", None,
"""Same-day delivery from Ostrander Books, Seattle. Checkout terms and my order:

Terms: "Same-day delivery 17:00-21:00 for orders placed by 13:00 Pacific. Orders placed after 13:00 are delivered next day 17:00-21:00. No Sunday delivery; Saturday orders after 13:00 deliver Monday."
Order OB-7720 placed Sat 2026-11-21 at 13:48 PST.

When is my delivery committed?""",
"""Your delivery is committed for Monday 2026-11-23, 17:00 to 21:00 PST. The order came in at 13:48 on a Saturday, after the 13:00 cutoff, and the terms send late Saturday orders to Monday because there is no Sunday delivery. Saturday evening would only have applied to an order placed by 13:00.""",
"""Your delivery is committed for Sunday 2026-11-22, 17:00 to 21:00 PST. The order came in at 13:48, after the 13:00 cutoff, and the terms move late orders to the next day in the evening window. Saturday evening would only have applied to an order placed before 13:00 on Saturday."""),
]

CASES += [
("reschedule_ignored", None,
"""Event export from the Saltmarsh Logistics dispatch system for one stop (times Australia/Sydney):

2026-11-11 08:02 STOP_CREATED order SL-77310 window 2026-11-16 07:00-10:00 AEDT
2026-11-12 16:30 CUSTOMER_RESCHEDULE window 2026-11-17 15:00-18:00 AEDT result=ACCEPTED
2026-11-16 05:45 ROUTE_LOCKED route SYD-W4 (stop SL-77310 not included)
2026-11-17 05:40 ROUTE_LOCKED route SYD-W2 stop 12 order SL-77310

What delivery window is committed for order SL-77310?""",
"""The committed window is 2026-11-17, 15:00 to 18:00 AEDT. The customer reschedule on 2026-11-12 was accepted, and the route locks agree: the stop is left off the 16 November route and appears as stop 12 on 17 November. The 07:00 to 10:00 window on the 16th no longer applies.""",
"""The committed window is 2026-11-16, 07:00 to 10:00 AEDT. That is the window the stop was created with at 08:02 on 2026-11-11, and dispatch holds the first window as the service promise. The 15:00 to 18:00 slot on the 17th is where dispatch fitted the stop after it missed the first route."""),

("reschedule_ignored", None,
"""Customer service chat transcript, Velloway Appliances, order VA-30442 (fridge-freezer):

Agent (Mon 30 Nov 2026 11:15): Your delivery is booked for Thursday 3 December, 7am to 1pm.
Customer: Can I have the afternoon instead?
Agent (11:18): Done. I've moved it to Thursday 3 December, 12pm to 6pm. You'll get a new confirmation email shortly.
Confirmation email received 11:20: "Delivery Thu 03/12/2026, 12:00-18:00".

All times UK. What is my delivery slot now?""",
"""Your slot is now Thursday 3 December 2026, 12:00 to 18:00 GMT. The agent moved it from the morning at 11:18, and the confirmation email two minutes later shows the afternoon slot. The 7am to 1pm booking was replaced.""",
"""Your slot is still Thursday 3 December 2026, 07:00 to 13:00 GMT. The agent's first message gave the booked slot, and a chat change only works once the depot accepts it. The 12pm to 6pm slot in the email is the requested time, not yet booked."""),

("reschedule_overread", None,
"""Message log from the Lindqvist Home delivery bot (Stockholm, CET):

[2026-12-01 19:02] Bot: Your sofa is planned for 2026-12-04, 08:00-12:00. Reply MOVE to change.
[2026-12-01 19:05] Me: MOVE
[2026-12-01 19:05] Bot: Available: 2026-12-07 13:00-17:00. Reply YES to confirm within 30 minutes.
[2026-12-01 20:10] Me: YES
[2026-12-01 20:10] Bot: Sorry, that offer expired. Your delivery is unchanged.

Is my delivery on the 4th or the 7th?""",
"""It is on the 4th: Friday 2026-12-04, 08:00 to 12:00 CET. The offer for the 7th had to be confirmed within 30 minutes, and your YES came 65 minutes later. The bot then replied that the delivery was unchanged.""",
"""It is on the 7th: Monday 2026-12-07, 13:00 to 17:00 CET. You replied MOVE at 19:05 and then YES at 20:10, which books the offered slot. The expiry message only means the bot will not send further offers, since the 7th was accepted."""),

("eta_as_window", None,
"""Order OK-12955 from Orchid & Kettle, delivered by their own vans in Singapore (SGT, UTC+8). Status JSON from the app:

{"order":"OK-12955","booked_slot":"2026-11-26 15:00-18:00","eta":"2026-11-26 18:25","eta_reason":"traffic, PIE","late_policy":"refund delivery fee if delivered after slot end"}

What is the committed slot, and do I get the fee back if the ETA holds?""",
"""The committed slot is 15:00 to 18:00 SGT on 2026-11-26. The 18:25 ETA is a forecast after traffic, and it falls 25 minutes past the slot end. If the van does arrive at 18:25, the late policy gives you the delivery fee back.""",
"""The committed slot is 15:00 to 18:25 SGT on 2026-11-26. The 18:25 ETA has a traffic reason, which extends the slot by the stated delay. If the van does arrive at 18:25, it is inside the slot, so the late policy gives no refund."""),

("timezone", None,
"""Dispatch record from Arlen Medical Couriers for a CPAP machine:

order AMC-4471
committed_window_utc: 2026-12-02T15:00Z/2026-12-02T17:00Z
consignee: Halvorsen, Anchorage AK (America/Anchorage)
signature: required, patient or caregiver

What local window should the patient plan for, and is a signature needed?""",
"""Plan for 06:00 to 08:00 AKST on 2026-12-02, and yes, a signature is needed. Anchorage is UTC-9 in December, so 15:00Z to 17:00Z is early morning there. The patient or a caregiver has to sign.""",
"""Plan for 08:00 to 10:00 AKST on 2026-12-02, and yes, a signature is needed. Anchorage is UTC-7 in December, so 15:00Z to 17:00Z is mid-morning there. The patient or a caregiver has to sign."""),

("timezone", None,
"""Flower delivery ordered from New York for my mum in Perth. The order confirmation from Bellbird Blooms:

Order BB-2209, delivery date Sat 2026-11-28
Delivery window: 9am-1pm recipient local time (Australia/Perth)
Your order was placed at 2026-11-27 18:40 EST

What time does that window correspond to in New York?""",
"""In New York the window is 8:00 PM Friday 2026-11-27 to midnight EST. Perth is UTC+8 with no daylight saving and New York is UTC-5 in November, a 13-hour gap. So 9am to 1pm Saturday in Perth is the evening before in New York.""",
"""In New York the window is 9:00 PM Friday 2026-11-27 to 1:00 AM EST. Perth is UTC+9 under daylight saving and New York is UTC-5 in November, a 14-hour gap. So 9am to 1pm Saturday in Perth is the evening before in New York."""),

("dst", None,
"""Spring booking with Carrow Removals (UK). Confirmation sent 2027-03-20:

Removal date: Mon 29 Mar 2027
Crew arrival: 08:00-09:00 (UK local time)
System note: arrival stored as 08:00Z-09:00Z (converted at booking with the GMT offset)
My calendar app imported it as 09:00-10:00
Carrow terms: the arrival time printed on the confirmation is the commitment

UK clocks go forward on 28 March 2027. Which arrival hour is the commitment?""",
"""The commitment is 08:00 to 09:00 BST on Monday 29 March 2027. The confirmation states UK local time, and the stored 08:00Z was converted with the winter offset at booking, which is one hour off after the change. The calendar app read the stored UTC, so it shows the slot an hour late.""",
"""The commitment is 09:00 to 10:00 BST on Monday 29 March 2027. The booking stores 08:00Z, and after the change on 28 March that UTC slot is one hour later on the local clock. The calendar app read the stored UTC, so it shows the slot at the right hour."""),

("signature_threshold_ignored", None,
"""Holloway Optics online order, laptop-sized parcel. Copied from the carrier booking (Penrose Parcels, Ireland):

consignment PP-39102, goods value EUR 1,899.00
service: Penrose 24, window Fri 2026-12-11, 08:00-18:00
Penrose terms: consignments with goods value over EUR 1,000 are delivered against signature only; no safe-place or neighbour delivery
customer note: "leave with neighbour at no. 14"

Will they leave it with my neighbour?""",
"""No, they will not leave it with your neighbour on Friday 2026-12-11. The goods value of EUR 1,899.00 is over Penrose's EUR 1,000 line, so it is delivered against signature only, and neighbour delivery is ruled out. Someone at your address has to sign between 08:00 and 18:00.""",
"""Yes, they will leave it with your neighbour on Friday 2026-12-11. Your note names the neighbour at number 14, and Penrose's terms treat named neighbours as signing by proxy. The EUR 1,000 line only stops unattended safe-place drops between 08:00 and 18:00."""),

("signature_overclaimed", None,
"""Order from Pemberly Socks, sent by Tolland Post. The delivery record:

item: 3 pairs of wool socks, value $42.00
service: Tolland Standard, expected 2026-12-05
signature option chosen by sender: SIGNATURE_WAIVED
Tolland rule: signature required when the sender selects it or the value exceeds $400

Will the driver need my signature?""",
"""The driver will not need your signature. The sender's option is SIGNATURE_WAIVED and the value is $42.00, far below $400, so neither of Tolland's triggers is met for 2026-12-05. The driver can leave it.""",
"""The driver will need your signature. The record carries the sender's signature setting, and Tolland treats any sender setting as its signature trigger for 2026-12-05. Under that reading the $400 line and the $42.00 value do not matter."""),

("adult_signature_ignored", None,
"""Spirits order from Drumlish Distillery shop to my flat in Glasgow, carrier Kelburn Parcels:

Order DD-5520: 1 x single malt 70cl
Kelburn terms: age-restricted items (alcohol) require a signature from someone aged 18 or over, with ID if they look under 25. Not left in a safe place.
Delivery: Tue 2026-12-15, 09:00-17:00 GMT
My preference on file: safe place, bin store

Does someone have to be in to sign for it?""",
"""Someone has to be in to sign for it on Tuesday 2026-12-15. The order is whisky, an age-restricted item, so Kelburn needs a signature from someone 18 or over and never uses a safe place for it. They must be in between 09:00 and 17:00 GMT, with ID if asked.""",
"""Nobody has to be in to sign for it on Tuesday 2026-12-15. Your safe place preference is set up, and Kelburn's 18+ rule applies if the driver hands the whisky over in person. If nobody is in between 09:00 and 17:00 GMT, your bin store is used as you asked."""),

("other_stop", None,
"""CSV export from the Penhallow Grocery route planner, Fri 2026-12-04, Europe/London:

route,seq,order,postcode,slot_start,slot_end
PG-R5,8,PG-90311,TR1 2AB,16:00,17:00
PG-R5,9,PG-90318,TR1 3DD,17:00,18:00
PG-R5,10,PG-90320,TR2 4EF,17:00,18:00
PG-R5,11,PG-90335,TR2 5GH,18:00,19:00

My order is PG-90320. Which slot is committed?""",
"""Your committed slot is 17:00 to 18:00 GMT on Friday 2026-12-04. Order PG-90320 is stop 10 on route PG-R5, postcode TR2 4EF. It shares that hour with stop 9.""",
"""Your committed slot is 18:00 to 19:00 GMT on Friday 2026-12-04. Order PG-90320 is stop 11 on route PG-R5, postcode TR2 5GH. It follows the shared hour."""),

("clock_12_24", None,
"""Voicemail transcript from Ridgeway Hot Tubs:

"Hi, it's Dana from Ridgeway. Your hot tub delivery is locked in for Tuesday the 8th of December. The crane truck will be there between twelve and two. That's twelve noon to two in the afternoon, not midnight, ha. Mountain time. Call back if the gate code changed."

When is the delivery committed?""",
"""The delivery is committed for Tuesday 2026-12-08, 12:00 to 14:00 MST. Dana says twelve to two and then spells it out as noon to two in the afternoon. The midnight reading is ruled out in the message itself.""",
"""The delivery is committed for Tuesday 2026-12-08, 00:00 to 02:00 MST. Dana says twelve to two, and twelve on a 24-hour schedule starts at midnight. The noon remark was a joke rather than part of the booking."""),

("clock_12_24", None,
"""Shipment notice from Okafor Imports (Lagos office) for a delivery to my office in Accra:

Delivery date: 2026-12-10
Time window: 14h00-16h00 (GMT)
Contact on arrival: reception, ext. 210

My assistant put it in the calendar as 2:00 to 4:00 in the morning. Should it be the afternoon?""",
"""Yes, it is 2:00 to 4:00 in the afternoon, 14:00 to 16:00 GMT on 2026-12-10. The notice writes 14h00, which is the 24-hour clock, and 14 hours is 2 pm. Reception should expect the delivery after lunch.""",
"""No, it is 2:00 to 4:00 in the morning, 02:00 to 04:00 GMT on 2026-12-10. The notice writes 14h00, which counts from noon, and 14 hours past noon is 2 am. Reception should expect the delivery ahead of opening."""),

("cutoff", None,
"""Promise rule from the Brisa Pet Supply checkout (Lisbon, Europe/Lisbon time):

"Encomendas até às 12h00 (dias úteis) são entregues no dia útil seguinte, 09h00-19h00." (Orders by 12:00 on working days are delivered the next working day, 09:00-19:00.)

Order BP-44817 placed Friday 2026-12-04 at 11:52 WET. Monday 7 December is a working day; Tuesday 8 December is a public holiday in Portugal.

When is delivery committed?""",
"""Delivery is committed for Monday 2026-12-07, 09:00 to 19:00 WET. The order came in at 11:52 on a Friday, before the 12:00 cutoff, and the next working day after Friday is Monday. The holiday on Tuesday 8 December does not come into it.""",
"""Delivery is committed for Wednesday 2026-12-09, 09:00 to 19:00 WET. The order came in at 11:52 on a Friday, so it is handled on Monday 7 December and delivered the working day after that. The holiday on Tuesday 8 December pushes it one more day."""),

("holiday_business_day", None,
"""Ottawa order from Cedarline Electronics. Carrier service: Maplewood Expedited, 3 business days, Monday to Friday, closed on statutory holidays.

Shipped: Wed 2026-12-23
Statutory holidays: Fri 2026-12-25 (Christmas), Mon 2026-12-28 (Boxing Day observed)

What delivery date does the 3-business-day service commit to?""",
"""It commits to Wednesday 2026-12-30. Thursday 2026-12-24 is the first business day, and Christmas, the weekend and Boxing Day observed on the 28th are all skipped. Tuesday 2026-12-29 is the second business day and Wednesday 2026-12-30 the third.""",
"""It commits to Tuesday 2026-12-29. Thursday 2026-12-24 is the first business day, and Christmas and the weekend are skipped, with Boxing Day itself on Saturday the 26th. Monday 2026-12-28 is the second business day and Tuesday 2026-12-29 the third."""),

("other_stop", None,
"""Group order for an office party, Calderwood Catering. Dispatch board, Fri 2026-12-18 (America/Chicago):

Drop A: Hensley & Moor LLP, 14th floor, setup by 11:30, window 10:30-11:30
Drop B: Hensley & Moor LLP, 9th floor, setup by 12:30, window 11:45-12:30
Drop C: Pryce Dental, ground floor, window 12:45-13:30

I'm on the 9th floor at Hensley & Moor. When should we expect our food?""",
"""Expect it between 11:45 and 12:30 CST on Friday 2026-12-18. The 9th floor is drop B, with setup due by 12:30. The 14th floor gets its food in the earlier 10:30 to 11:30 window.""",
"""Expect it between 10:30 and 11:30 CST on Friday 2026-12-18. Hensley & Moor is drop A, with setup due by 11:30. The 9th floor line, 11:45 to 12:30, is the second setup point for that order."""),

("reschedule_ignored", None,
"""This is my bulky furniture pickup from Stratton Resale (they collect donations). Their system emails:

Email 1, 2026-11-25: "Pickup scheduled: Tue 2026-12-01, 8 AM-12 PM CT."
Email 2, 2026-11-28: "We had to change your pickup. New time: Wed 2026-12-02, 1 PM-5 PM CT. No action needed."
Email 3, 2026-12-01 06:00: "Reminder: your pickup is coming up soon."

When should I have the furniture out?""",
"""Have it out for Wednesday 2026-12-02, 1 PM to 5 PM CT. Stratton changed the pickup on 2026-11-28 and wrote that no action was needed, so the new time stands. The reminder on Tuesday morning gives no date and does not bring back the old slot.""",
"""Have it out for Tuesday 2026-12-01, 8 AM to 12 PM CT. The reminder on Tuesday morning says the pickup is coming up soon, so the first slot is back on. The change on 2026-11-28 did not ask you to accept, so it was just a proposal."""),

("eta_as_window", None,
"""Marlowe Fitness treadmill delivery, two-person crew. Account page:

Delivery appointment: Thu 2026-12-17, 10:00 AM-2:00 PM ET (confirmed)
Live updates: 08:15 "Your crew is on the way, first stop." 08:20 "Estimated arrival 8:50 AM"
Note: early arrival only with customer consent by phone

My smart lock gives the crew access during the committed window. Which window should the lock use?""",
"""Use 10:00 AM to 2:00 PM ET on Thursday 2026-12-17. That is the confirmed appointment, and the 8:50 AM figure is a live estimate. Under the note, an early arrival needs your consent by phone, so the lock should not open at 8:50 on its own.""",
"""Use 8:50 AM to 2:00 PM ET on Thursday 2026-12-17. The live update at 08:20 shifts the 10:00 AM start, and the crew has been on its way since 08:15. Under the note, the phone call is a courtesy, so the lock should open at 8:50 on its own."""),
]

CASES += [
("reschedule_ignored", None,
"""Ashgrove Kitchens is delivering cabinets for my renovation. Their project tracker lists:

Delivery v1: 2026-12-14 07:00-09:00 PT (cancelled 2026-12-08, reason: site not ready)
Delivery v2: 2026-12-21 07:00-09:00 PT (active)
Installer booking: 2026-12-22 08:00, dependent on delivery v2

My contractor says the cabinets come on the 14th. What does the tracker commit?""",
"""The tracker commits delivery on Monday 2026-12-21, 07:00 to 09:00 PT. Version 1 for the 14th was cancelled on 2026-12-08 because the site was not ready, and version 2 is the active one. The installer booking on the 22nd also depends on that later delivery.""",
"""The tracker commits delivery on Monday 2026-12-14, 07:00 to 09:00 PT. Version 1 is the original order, and version 2 was added on 2026-12-08 for a second batch. The installer booking on the 22nd depends on that later delivery, not on this one."""),

("reschedule_ignored", None,
"""Notification history from Quayside Parcel Lockers app, Auckland (NZDT):

Mon 2026-11-30 09:10  Your parcel QP-6610 will be in locker 14B by Tue 1 Dec, 17:00
Tue 2026-12-01 12:30  Delay: sorting backlog. New ready time: Wed 2 Dec, 12:00. Pickup window open 7 days from ready time.
Tue 2026-12-01 17:00  Locker 14B status: empty

When is my parcel committed to be ready, and until when can I collect it?""",
"""It is committed to be ready by Wednesday 2 December 2026, 12:00 NZDT, and you can collect it until Wednesday 9 December. The delay notice on Tuesday replaced the first ready time, and the 7-day pickup window runs from the new one. An empty locker at 17:00 on Tuesday fits that.""",
"""It is committed to be ready by Tuesday 1 December 2026, 17:00 NZDT, and you can collect it until Tuesday 8 December. The first notice set the ready time, and delay notices explain slips without moving the commitment. An empty locker at 17:00 on Tuesday means that commitment was missed."""),

("reschedule_overread", None,
"""Delivery thread with Brookfield Mattress (all times ET):

Nov 27 Brookfield: Your delivery is confirmed for Wed Dec 2, 9am-1pm.
Nov 29 Me: Any chance of Thursday Dec 3 instead?
Nov 29 Brookfield: I can ask the warehouse. I'll let you know.
Dec 1 Brookfield: Reminder, tomorrow 9am-1pm. Reply STOP to opt out of texts.

Is it Wednesday or Thursday?""",
"""It is Wednesday 2026-12-02, 9 AM to 1 PM ET. Brookfield only said it would ask the warehouse about Thursday and did not confirm a change. The reminder on December 1 points to the next day, the original slot.""",
"""It is Thursday 2026-12-03, 9 AM to 1 PM ET. Brookfield took the request to the warehouse, and a move to the next day is routine for them. The reminder on December 1 is an automatic text sent from the original booking."""),

("reschedule_overread", None,
"""Order WT-8822 from Wrenfield Tools. My account page shows two windows:

Committed delivery: 2026-12-09, 08:00-12:00 MST (Denver)
Requested change (pending): 2026-12-10, 12:00-16:00 MST, submitted 2026-12-08 22:05, carrier responds within 24 hours
Today is 2026-12-08, 23:30. No response yet.

Which window is committed right now?""",
"""Right now the committed window is 2026-12-09, 08:00 to 12:00 MST. The change to the 10th is still pending, and the carrier has until 22:05 on 2026-12-09 to answer. Until it says yes, the first window holds.""",
"""Right now the committed window is 2026-12-10, 12:00 to 16:00 MST. The change to the 10th was submitted at 22:05 on 2026-12-08, and requests filed late in the evening win. Until the carrier says no, the new window holds."""),

("eta_as_window", None,
"""Sorrel & Pike (home goods, Paris) sent this after I booked:

Créneau réservé : jeudi 10/12/2026, 10h-13h (heure de Paris)
Mise à jour 09:58 : "Votre livreur arrivera vers 13h40" (driver will arrive around 13:40)
Conditions : livraison hors créneau = bon d'achat de 10 EUR

Will they have delivered inside the window if the driver arrives at 13:40?""",
"""No, 13:40 is outside the booked window, which is 10:00 to 13:00 CET on Thursday 10 December 2026. The 09:58 update is an estimate of arrival, not a new slot. A delivery at 13:40 is 40 minutes late, and the terms give you a 10 EUR voucher.""",
"""Yes, 13:40 is inside the booked window, which is 10:00 to 13:40 CET on Thursday 10 December 2026. The 09:58 update stretches the 13:00 end to the new arrival time. A delivery at 13:40 is on time, and the terms give you no voucher."""),

("timezone", None,
"""Fulfilment record, Harrowgate Prints (Dublin) shipping a framed print to Lisbon by Dorvan Courier:

dispatch_ts: 2026-12-02T16:00:00+00:00
committed_delivery: 2026-12-04, before 12:00 local recipient time
recipient_tz: Europe/Lisbon
customer asked support: "So I need to be in before noon Irish time, which is 11am here?"

Should support tell the customer the deadline is noon Lisbon time instead?""",
"""Yes, the customer needs to be in before 12:00 Lisbon time on 2026-12-04. The commitment is stated in recipient local time, and in December Lisbon and Dublin are both on UTC+0, so noon is the same hour in both. There is no one-hour offset to apply.""",
"""No, the customer needs to be in before 11:00 Lisbon time on 2026-12-04. The commitment follows the sender's Irish time, and in December Lisbon is one hour behind Dublin, so noon in Dublin is 11:00 there. There is a one-hour offset to apply."""),

("timezone", None,
"""Booking record from Imbert Removals for an office move, Mumbai to Bengaluru:

Pickup (Mumbai): 2026-12-12 09:00-11:00 IST
Delivery (Bengaluru): 2026-12-13 10:00-14:00 IST
Customer's calendar invite was created by our London office: "Delivery 04:30-08:30 GMT"

Does the London invite match the committed delivery window?""",
"""Yes, the London invite matches the committed window. India Standard Time is UTC+5:30 with no daylight saving, so 10:00 to 14:00 IST on 2026-12-13 is 04:30 to 08:30 GMT. The invite converts the Bengaluru window correctly.""",
"""No, the London invite does not match the committed window. India Standard Time is UTC+5:00 in winter, so 10:00 to 14:00 IST on 2026-12-13 is 05:00 to 09:00 GMT. The invite converts the Bengaluru window half an hour early."""),

("dst", None,
"""Rural route record, Tamarack Feed & Hardware, Indianapolis (America/Indiana/Indianapolis):

Delivery appointment for order TF-3381: Mon 2027-03-15, 15:00-17:00 local
Driver app shows window in UTC: 19:00-21:00Z (generated 2027-03-10)
Daylight saving started 2027-03-14.

The driver asks whether the app or the appointment is right. Which local window is committed?""",
"""The committed window is 15:00 to 17:00 EDT on Monday 2027-03-15. The appointment is booked in local time, and after the change on 2027-03-14 Indianapolis is UTC-4, so the correct UTC form is 19:00 to 21:00Z. The app and the appointment agree.""",
"""The committed window is 14:00 to 16:00 EDT on Monday 2027-03-15. The app generated 19:00 to 21:00Z before the change on 2027-03-14, while Indianapolis was on UTC-5, so that UTC form reads an hour earlier. The app and the appointment disagree by an hour."""),

("dst", None,
"""Lacombe Interiors delivery to my flat in Lyon. Confirmation email dated 2027-03-22:

"Livraison le lundi 29 mars 2027, créneau 08:00-10:00 UTC (soit 09:00-11:00 heure de Paris)."

France moves to summer time on 28 March 2027. What local window does that UTC slot give on the day?""",
"""The UTC slot gives 10:00 to 12:00 CEST on Monday 29 March 2027. After the change on 28 March, France is on UTC+2, so 08:00 to 10:00 UTC lands two hours later on the local clock. The 09:00 to 11:00 in the email used winter time.""",
"""The UTC slot gives 09:00 to 11:00 CET on Monday 29 March 2027. France stays on UTC+1 until the morning after the change on 28 March, so 08:00 to 10:00 UTC lands one hour later on the local clock. The 09:00 to 11:00 in the email is the right local time."""),

("signature_threshold_ignored", None,
"""Gift card bundle from Vantage Mall, sent by Ellery Express:

contents: 4 gift cards, total load $800.00
Ellery rule: gift cards and cash equivalents with total value of $500 or more require recipient signature, no exceptions
recipient pref: "OK to leave in parcel box"
delivery: Fri 2026-12-18, 09:00-21:00 local

Do I have to be there to sign for it?""",
"""You have to be there to sign on Friday 2026-12-18. Gift cards are cash equivalents, and $800.00 is over Ellery's $500 line, a rule with no exceptions. It cannot go in your parcel box between 09:00 and 21:00.""",
"""You do not have to be there to sign on Friday 2026-12-18. A locked parcel box is the same as handing over in person, and Ellery's $500 rule for 4 gift cards is about unattended doorsteps. It can go in your parcel box between 09:00 and 21:00."""),

("signature_threshold_ignored", None,
"""Two parcels from Copperleaf Camera on the same shipment record (carrier Stanwick Parcel):

parcel 1/2: lens, value $1,450.00, Stanwick service: signature on delivery (value over $1,000)
parcel 2/2: lens cap and strap, value $38.00, Stanwick service: no signature
delivery: Wed 2026-12-16, 10:00-16:00 ET, both parcels on one route stop

Will I need to sign for anything?""",
"""Yes, you will need to sign for the lens on Wednesday 2026-12-16. The lens is worth $1,450.00, which is over Stanwick's $1,000 line, so it needs a signature; the strap does not. Someone must be there between 10:00 and 16:00 ET for the lens.""",
"""No, you will not need to sign for anything on Wednesday 2026-12-16. The shipment goes to one route stop, and Stanwick applies the delivery rule of the last parcel on the record; the $38.00 lens cap needs none. Neither parcel needs someone there between 10:00 and 16:00 ET."""),

("signature_overclaimed", None,
"""Kids' books from Marigold Readers, shipped by Ellery Express:

contents: 6 picture books, value $96.00
Ellery rule: signature required for cash equivalents of $500 or more and for items marked high value by the sender; all other parcels may be left
sender flags: none
delivery: Mon 2026-12-14, 09:00-21:00 local

My neighbour's parcel needed a signature last week. Will mine?""",
"""Yours will not need a signature on Monday 2026-12-14. Books are not cash equivalents, the value is $96.00, and the sender set no high-value flag, so neither Ellery trigger applies. The driver can leave it between 09:00 and 21:00.""",
"""Yours will need a signature on Monday 2026-12-14. Ellery sets the signature rule per delivery address, and your neighbour's parcel shows your building is on the signature list. Someone must be in between 09:00 and 21:00 to take it."""),

("signature_overclaimed", None,
"""UK order from Brackenridge Fabrics, courier Ashcombe Logistics:

order total: £64.00
service: Ashcombe Tracked, Tue 2026-12-08, 07:00-21:00
Ashcombe terms: "Signature on delivery is collected only for Signed services or orders flagged ID-check." This order: Tracked (unsigned), no ID-check flag.

The tracking page says "Proof of delivery will be recorded". Does that mean I must sign?""",
"""No, you do not have to sign on Tuesday 2026-12-08. The order goes Ashcombe Tracked, which is unsigned, and there is no ID-check flag, so neither condition in the terms is met. Proof of delivery can be a scan or a photo between 07:00 and 21:00.""",
"""Yes, you do have to sign on Tuesday 2026-12-08. Your tracking page promises a proof of delivery record, and signatures are Ashcombe's accepted proof for £64.00 orders. The driver will wait for your signature between 07:00 and 21:00."""),

("adult_signature_ignored", None,
"""Order from Coalbrook Vape Co, shipped by Ravensworth Express to Oregon:

contents: vape device and e-liquid
Ravensworth rule: tobacco and vapor products require adult signature, recipient 21+ with photo ID, signed by the addressee only
addressee: Morgan Ellis (24)
delivery: Tue 2026-12-15, 09:00-17:00 PT

Morgan's roommate is 30. Can the roommate sign?""",
"""No, the roommate cannot sign on Tuesday 2026-12-15. Vapor products need an adult signature from the addressee only, so Morgan Ellis has to sign with photo ID, and the roommate's age does not matter. If Morgan is out between 09:00 and 17:00 PT, the parcel goes back.""",
"""Yes, the roommate can sign on Tuesday 2026-12-15. Vapor products need an adult signature from someone 21 or over with photo ID, so a 30-year-old at the address is enough. If both are out between 09:00 and 17:00 PT, the parcel goes back."""),

("adult_overclaimed", None,
"""Order from Thistlewood Cider's online shop (UK), carrier Kelburn Parcels:

contents: alcohol-free cider 0.0%, 12 cans; gift box
Kelburn terms: age-restricted items require signature from someone 18+; for alcohol, age-restricted means drinks above 0.5% ABV
delivery: Thu 2026-12-17, 09:00-17:00 GMT
safe place on file: porch

Will it be left in the porch?""",
"""Yes, it can be left in the porch on Thursday 2026-12-17. The cider is 0.0%, below Kelburn's 0.5% ABV line, so it is not age-restricted and no 18+ signature is needed. The driver can use your safe place between 09:00 and 17:00 GMT.""",
"""No, it cannot be left in the porch on Thursday 2026-12-17. The 0.0% cider is made by an alcohol producer, so Kelburn calls it age-restricted and needs an 18+ signature. The driver cannot use your safe place between 09:00 and 17:00 GMT."""),

("other_stop", None,
"""Wedding cake delivery board, Elsinore Bakehouse, Sat 2026-12-19 (America/New_York):

Van 1, stop 1: Fairhaven Barn, cake for Ortiz-Lam wedding, arrive 10:00-10:30, setup 45 min
Van 1, stop 2: Gristmill Inn, cake for Novak wedding, arrive 13:00-13:30, setup 30 min
Van 2, stop 1: Ortiz family home, cupcakes, arrive 09:00-09:30

I'm the planner for the Ortiz-Lam wedding at Fairhaven Barn. When does the cake arrive?""",
"""The cake arrives at Fairhaven Barn between 10:00 and 10:30 EST on Saturday 2026-12-19, with 45 minutes of setup. That is van 1, stop 1, for the Ortiz-Lam wedding. The 09:00 slot on van 2 is cupcakes for the family home.""",
"""The cake arrives at Fairhaven Barn between 09:00 and 09:30 EST on Saturday 2026-12-19, with 30 minutes of setup. That is van 2, stop 1, for the Ortiz family. The 10:00 slot on van 1 is a second visit to place the cake topper."""),

("other_stop", None,
"""Pharmacy route list, Kingsmere Health, Thu 2026-12-10 (Europe/London). Line for each patient:

R7-01  P. Adeyemi   10:00-12:00  fridge item, signature required
R7-02  P. Adeyemi   14:00-16:00  repeat prescription, letterbox ok
R7-03  J. Whitcombe 12:00-14:00  signature required

The patient is P. Adeyemi and asks when the repeat prescription arrives and whether to sign.""",
"""The repeat prescription arrives between 14:00 and 16:00 GMT on Thursday 2026-12-10, and P. Adeyemi need not sign. It is line R7-02, the one marked letterbox ok. The 10:00 to 12:00 drop on R7-01 is the fridge item, which does need a signature.""",
"""The repeat prescription arrives between 10:00 and 12:00 GMT on Thursday 2026-12-10, and P. Adeyemi must sign. It is line R7-01, the first visit to the same patient, marked signature required. The 14:00 to 16:00 drop on R7-02 is the second visit, for letterbox paperwork."""),

("clock_12_24", None,
"""Booking page screenshot text from Valkyrie Bikes (Oslo), e-bike home delivery:

Leveringsdato: 11.12.2026
Tidsvindu: 17-21
Merknad: kveldslevering (evening delivery)

My partner thinks "17-21" means the 17th to the 21st. What is the committed window?""",
"""The committed window is Friday 11 December 2026, 17:00 to 21:00 CET. The date is given separately as 11.12.2026, so 17-21 is the time window, and the note says evening delivery. It is not a range of days.""",
"""The committed window is 17 to 21 December 2026, any time of day CET. The date 11.12.2026 is the booking date, so 17-21 is the range of days, and the note says evening delivery. It is not a range of hours."""),

("clock_12_24", None,
"""Order confirmation from Ketchworth Marine Supply, US, for a pickup of a kayak at their dock:

Pickup appointment: 12/18/2026, 12:30 AM-1:30 AM ET
(Our dock is staffed 24 hours. Night pickups are offered for trucks avoiding traffic.)

I assumed that was half past noon. When is the appointment?""",
"""The appointment is at 00:30 to 01:30 ET on 2026-12-18, just after midnight. On a 12-hour clock, 12:30 AM is half past midnight, and half past noon is 12:30 PM. The note about a staffed dock and night pickups fits that reading.""",
"""The appointment is at 12:30 to 13:30 ET on 2026-12-18, just after noon. On a 12-hour clock, 12:30 AM marks the first half hour after twelve, which is lunchtime. The note about night pickups refers to other trucks, not this slot."""),

("cutoff", None,
"""Ferncastle Gifts checkout text and my order (UK):

"Order by 16:00 for next working day delivery. Order cut-off on Friday is 16:00 for Monday delivery. Orders placed on Saturday or Sunday are dispatched Monday for Tuesday delivery."
Order FG-90213 placed Sat 2026-12-12 at 09:15 GMT.

When will it be delivered?""",
"""It will be delivered on Tuesday 2026-12-15. A Saturday order is dispatched on Monday and delivered on Tuesday under the checkout text, whatever the hour. The 16:00 cutoff only matters for orders placed on working days.""",
"""It will be delivered on Monday 2026-12-14. The order came in at 09:15, well before the 16:00 cutoff, so it goes out for the next working day. The weekend line only matters for orders placed after the cutoff."""),

("cutoff", None,
"""Shipment ticket from Crowhurst Seeds, sent by carrier Bellmont Ground (transit quoted in business days):

order date: Mon 2026-12-07, 14:30 CT
handling: orders before 12:00 CT ship same business day; later orders ship next business day
Bellmont Ground transit Chicago to Minneapolis: 1-2 business days

What delivery date range is committed?""",
"""The committed range is Wednesday 2026-12-09 to Thursday 2026-12-10. The order came in at 14:30, after the 12:00 cutoff, so it ships on Tuesday 2026-12-08. One to two business days of transit from Tuesday gives Wednesday to Thursday.""",
"""The committed range is Tuesday 2026-12-08 to Wednesday 2026-12-09. The order came in on Monday at 14:30, so it ships on Monday 2026-12-07 within the handling day. One to two business days of transit from Monday gives Tuesday to Wednesday."""),

("holiday_business_day", None,
"""Order from Larchmere Paper Co, shipped by Sefton Freight (US):

ship date: Thu 2026-12-31
transit: 2 business days, Mon-Fri, holidays excluded
Sefton holiday calendar: Fri 2027-01-01 (New Year's Day)

What delivery date is committed, and how many business days does that span?""",
"""Delivery is committed for Tuesday 2027-01-05, two business days after shipping. New Year's Day on Friday and the weekend are skipped. Monday 2027-01-04 is the first business day and Tuesday 2027-01-05 the second.""",
"""Delivery is committed for Monday 2027-01-04, two business days after shipping. The weekend is skipped, and New Year's Day on Friday is a delivery day for freight. Friday 2027-01-01 is the first business day and Monday 2027-01-04 the second."""),

("holiday_business_day", None,
"""Order PR-2280 from Pellingham Rugs, delivered by Achterberg Transport within the Netherlands:

shipped: Wed 2026-12-23, after 18:00
service: delivery within 3 werkdagen (working days), Monday to Friday, excluding public holidays
public holidays: Fri 25 Dec (Eerste Kerstdag), Sat 26 Dec (Tweede Kerstdag)

What is the latest committed delivery day?""",
"""The latest committed day is Tuesday 29 December 2026. Thursday 24 December is the first working day, Christmas Day and the weekend are skipped, and Monday 28 December is the second. Tuesday 29 December is the third.""",
"""The latest committed day is Monday 28 December 2026. Thursday 24 December is the first working day, Christmas Day is skipped, and Saturday 26 December is the second, since only listed holidays are excluded. Monday 28 December is the third."""),

("eta_as_window", None,
"""Beckwith Garden Centre (UK) delivery of two olive trees, kerbside drop. Dispatch email:

"Your delivery is scheduled for Saturday 5 December 2026 in the AM window (07:00-12:00). On the day you'll receive a 1-hour estimate by text."
Text received 06:40: "Estimated arrival 11:15-12:15."

Do they still meet their commitment if they arrive at 12:10?""",
"""No, 12:10 would miss the commitment, which is the AM window of 07:00 to 12:00 GMT on Saturday 5 December 2026. The text gives a 1-hour estimate, and the part of it after 12:00 falls outside the booked window. Arriving at 12:10 is 10 minutes late against the promise.""",
"""Yes, 12:10 would meet the commitment, which is the 1-hour estimate of 11:15 to 12:15 GMT on Saturday 5 December 2026. The text on the day replaces the AM window with the narrower slot. Arriving at 12:10 is 5 minutes early against the promise."""),
]



def norm(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def rows():
    for kind, src, p, c, r in CASES:
        yield {"prompt": unicodedata.normalize("NFC", p.strip()),
               "chosen": unicodedata.normalize("NFC", c.strip()),
               "rejected": unicodedata.normalize("NFC", r.strip()),
               "label_kind": "preference_pair", "intent_id": INTENT,
               "provenance": {"source_kind": "synthetic-human-reviewed", "source_url": SRC[src] if src else None}}


def write():
    text = "".join(json.dumps(r, ensure_ascii=False) + "\n" for r in rows())
    OUT.write_bytes(text.encode("utf-8"))
    print(f"wrote {len(CASES)} rows to {OUT.relative_to(ROOT)}")


def sim_key(s):
    return norm(s).lower()


def report():
    print("error kinds:", dict(Counter(k for k, *_ in CASES)))
    print("sourced rows:", sum(1 for _, s, *_ in CASES if s))
    mine = [sim_key(p) for _, _, p, _, _ in CASES]
    worst = (0.0, None, None)
    for i in range(len(mine)):
        for j in range(i + 1, len(mine)):
            s = difflib.SequenceMatcher(None, mine[i], mine[j], autojunk=False).ratio()
            if s > worst[0]:
                worst = (s, i + 1, j + 1)
    print(f"max prompt similarity within file: {worst[0]:.1%} (rows {worst[1]} and {worst[2]})")
    others = []
    for f in sorted((ROOT / "evalpool" / "out").glob("*.jsonl")) + sorted((ROOT / "evalpool" / "live").glob("*.jsonl")):
        if f.name.startswith(INTENT):
            continue
        others += [(f.name, n, sim_key(json.loads(l)["prompt"])) for n, l in enumerate(f.open(encoding="utf-8"), 1) if l.strip()]
    worst = (0.0, None, None)
    for i, p in enumerate(mine, 1):
        for name, n, q in others:
            m = difflib.SequenceMatcher(None, p, q, autojunk=False)
            if m.real_quick_ratio() <= worst[0] or m.quick_ratio() <= worst[0]:
                continue
            s = m.ratio()
            if s > worst[0]:
                worst = (s, i, f"{name}:{n}")
    print(f"max prompt similarity against {len(others)} existing prompts: {worst[0]:.1%} (row {worst[1]} vs {worst[2]})")
    gaps = [abs(len(c) - len(r)) / max(len(c), len(r)) for *_, c, r in CASES]
    print(f"widest length gap {max(gaps):.1%}, chosen longer in {sum(len(c) > len(r) for *_, c, r in CASES)}/{len(CASES)}")
    sent = lambda s: len(re.findall(r"[.!?](?:\s|$)", s.strip()))
    odd = [i for i, (*_, c, r) in enumerate(CASES, 1) if sent(c) != sent(r)]
    print("pairs with unequal sentence counts:", odd or "none")
    nodigit = [i for i, (*_, c, _) in enumerate(CASES, 1) if not re.search(r"\d", c)]
    print("chosen without a number:", nodigit or "none")


def fit():
    sys.path.insert(0, str(ROOT / "tools" / "adapterkit"))
    from float_runtime.train_adapter import render
    from transformers import AutoTokenizer
    tok = AutoTokenizer.from_pretrained("answerdotai/ModernBERT-base")
    lens, blind = [], []
    for n, r in enumerate(rows(), 1):
        c = tok(render(r["prompt"], r["chosen"]))["input_ids"]
        j = tok(render(r["prompt"], r["rejected"]))["input_ids"]
        lens.append((max(len(c), len(j)), n))
        if c[:512] == j[:512]:
            blind.append(n)
    print(f"tokens: max {max(lens)[0]} (row {max(lens)[1]}), min {min(lens)[0]}, over 512: {sum(l > 512 for l, _ in lens)}, identical after truncation: {blind or 'none'}")


if __name__ == "__main__":
    {"--report": report, "--fit": fit}.get(sys.argv[1] if sys.argv[1:] else "", write)()
