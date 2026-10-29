# Audit sample

Ten pairs per intent, every sixth line starting at line 1. One line each on why the chosen answer beats the rejected one. Open the JSONL at the given line to check.

Rewritten on 2026-10-29 so that both answers in a pair match in shape, sentence count and length, and differ only in the decisive fact named below. See "The pair shortcut test" in `README.md`.

## CONTRACT_OBLIGATION_AUDIT_GENERAL.jsonl

| Line | Why chosen wins |
|---|---|
| 1 | Customer pays by bank transfer, so the dispute had to reach Provider before the 2026-03-31 due date; the 2026-04-10 email is late and the undisputed $18,000 is overdue. |
| 7 | Nothing barred notice, so the vendor owed advance notice; telling the client on 2026-09-10, a week after producing on 2026-09-03, is a breach. |
| 13 | June's failure notice was due by 2026-07-07 and went out on 2026-07-10, so only April counts as a notified failure and the termination right has not arisen. |
| 19 | The compliance log is Provider's own record and must be kept to 2029-06-30, three years after the DPA ended, so purging it on 2027-01-15 breaches the retention clause. |
| 25 | The true-up counts the highest number in the year, 163, so 23 excess users at the full $480 come to $11,040, not the anniversary figure of 151. |
| 31 | Cancellation 53 days out lands in the 50% band ($20,000), and the clause credits the $10,000 deposit already paid, so $10,000 more is owed, not $20,000. |
| 37 | The 21 days are calendar days, so the deadline was 2026-06-21 and the 2026-06-25 check is late; a repaint after four years is ordinary wear, so the $600 deduction fails. |
| 43 | The 60 days run from actual delivery on 2026-08-25 and expired on 2026-10-24, so the Manuscript is deemed accepted and the second $10,000 is payable now. |
| 49 | Vendor's increase notice was due 90 days before renewal (2026-10-03); the 2026-10-15 email missed it, so no increase applies and the fee stays $64,000. |
| 55 | For damaged cargo the nine months run from delivery on 2026-01-12, so the 2026-09-30 claim is timely, with recovery capped at $2.00 x 800 lbs = $1,600. |

## TASK_EXECUTION_QUALITY_GENERAL.jsonl

| Line | Why chosen wins |
|---|---|
| 1 | The source text says 3 April 2026, so the date has to be 2026-04-03; the rejected answer reads the slash date month first and proposes 2026-03-04. |
| 7 | TP668 is non-refundable and the goal required a refundable fare, so the booking fails; the cheapest qualifying flight was KL1696 at EUR 274. |
| 13 | find recurses by default, so without -maxdepth 1 the command deletes old .log files in the subdirectories the task put off limits. |
| 19 | The last log line is a 504, so there are four 5xx responses, not three; the rejected answer accepts the agent's count. |
| 25 | The title is 62 characters, two over the 60-character limit; the rejected answer miscounts it as 58 and passes it. |
| 31 | The task sets no alignment, so the plain `|---|` delimiter row is valid GFM and the table passes; the rejected answer fails it on a right-alignment rule the task never stated. |
| 37 | Ticket C is a USD 1,200 refund, over the USD 500 line, so it belongs in finance-escalations; the rejected answer passes C and invents an identity rule for the API question in D. |
| 43 | URLs count as 23 characters, so the weighted length is 278 - 70 + 23 = 231, well under 280; the rejected answer judges the raw length against a 250 limit nobody set. |
| 49 | The limit is 512M, not the 512Mi the task asked for, about 24.9 MB short; the rejected answer calls the memory values a match and demands a CPU limit the task never asked for. |
| 55 | The comment states a delivery day and no opinion, which is the case the instructions reserve for neutral; the rejected answer reads satisfaction into a plain fact. |
