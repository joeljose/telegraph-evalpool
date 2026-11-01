# Evaluation-pool rows for DELIVERY_WINDOW_VERIFY_GENERAL

80 preference pairs in `evalpool/out/DELIVERY_WINDOW_VERIFY_GENERAL.jsonl`, built by `evalpool/build/delivery_window.py` from cases written by hand inside that script. Built 2026-11-01. Nothing has been uploaded or signed.

```bash
toolchain/run python3 -I evalpool/build/delivery_window.py            # write the file
toolchain/run python3 -I evalpool/build/delivery_window.py --report   # kinds, similarity, length gaps
toolchain/mlrun python -I evalpool/build/delivery_window.py --fit     # 512-token fit
toolchain/run python3 -I evalpool/check.py evalpool/out/DELIVERY_WINDOW_VERIFY_GENERAL.jsonl
```

## What the intent asks

Bounty #131: "Query asks what delivery appointment window, route slot or signature requirement a dispatch system has committed for a stop or order." Missions: consumer platform, consumer automation. The pool had 0 contributors when we looked (`research/bounties.md`).

What the node serves on 2026-11-01 (`GET https://devnode.telegraphprotocol.com/engine/v1/intents/DELIVERY_WINDOW_VERIFY_GENERAL`): class `judgment`, 12 miners. Ten of them are geocoders, a rail feed and a weather API with "delivery" in the name. One (ShipWire) answers with a language model over the facts in the request. The response schema has one scored field, `transit_days_max` (a number, business days), plus `is_estimate`. Because the scored field is a number, the node rejects a row whose `chosen` states no number (`schema_mismatch`), so every chosen answer here states a time or date. A few rows ask about business-day ranges and estimate flags directly, which is the part of the question closest to that schema.

## Scenario design

Real dispatch commitments are private, so every row is an invented record, the way our contract rows were. Each prompt pastes what a customer or a home automation would have in front of it: an order page, a route manifest or CSV export, a webhook, a chat or SMS thread, a voicemail transcript, a carrier rule. Then it asks which window, slot, day or signature requirement is committed.

What varies: furniture, groceries, appliances, pharmacy, wine and spirits, vape products, catering, removals, lockers, freight pallets, returns pickups, gift cards. Places in the US, Canada, UK, Ireland, Germany, France, the Netherlands, Portugal, Norway, Sweden, Australia, New Zealand, Singapore, India and Ghana. Time zones are given as IANA names, abbreviations or UTC offsets; some records are in UTC and some in local time. Dates run from 2026-10-26 to 2027-03-29 so that the US, EU, UK and Australian clock changes, Thanksgiving, Christmas, Boxing Day substitutes, New Year and a Portuguese holiday all come up. Weekdays and holidays were checked against a calendar.

Every prompt carries the facts needed to decide it. Where two sources in a record could conflict (a stored UTC slot against a local time in an email), the prompt states which one binds.

Company and person names are made up. Any match with a real firm is an accident. USPS is the one real carrier named, and only in the six rows that quote its rules.

## Policy sources

Six rows quote a public USPS page, and the quote decides the answer. They carry that page as `source_url`. The quotes were checked against the pages as downloaded on 2026-11-01 (curly apostrophes on the page are straight in the rows).

| Page | Quote used | Rows |
|---|---|---|
| https://www.usps.com/ship/insurance-extra-services.htm | "This service requires the signature of an adult age 21 or over at the recipient's address." (Adult Signature Required) | 8 |
| same | "your item is delivered only after the addressee or their authorized agent verifies their identity, proves that they're 21 years of age or older, and signs for it." (Adult Signature Restricted Delivery) | 24 |
| https://www.usps.com/ship/mail-shipping-services.htm | "1-3 Day Guarantee by 6 PM" (Priority Mail Express) | 20 |
| same | "The expected delivery date does not come with a money-back guarantee." (Priority Mail footnote) | 21 |
| https://www.usps.com/ship/priority-mail-express.htm | "Sunday and holiday delivery available in many major markets for an additional fee" | 22 |
| same | "Price includes proof of delivery signature record (if requested at time of purchase)" | 23 |

We tried the FedEx signature page, the UPS alcohol page, Royal Mail Special Delivery, Canada Post, Australia Post and DHL time-definite pages. They returned 403, 404 or timed out, so no row quotes them. Every other carrier rule in the file (value thresholds, cutoffs, adult signature for alcohol at an invented carrier) belongs to an invented company, and those 74 rows have `source_url: null`.

## Provenance

Every row has `{"source_kind": "synthetic", "source_url": ...}`. Under the node's rule an exact `synthetic` always gives the class `unverified`, so the six rows with a USPS URL are `unverified` too, not `attested`. `synthetic-human-reviewed` was not set: no person has read these pairs yet. **The label may change after a human review**, and if it does, rebuild the file with the new `source_kind` and re-run the checks before signing.

## How the wrong answers are wrong

Each pair is twins: same opening shape, same number of sentences, length within 15%, and the wrong answer reasons in the same confident voice from a fact in the record. One mistake per pair. The error kind is kept in the script, not in the file.

| Error kind | What the rejected answer does | Pairs |
|---|---|---|
| `eta_as_window` | takes a live ETA, estimate or expected date as the commitment | 9 |
| `reschedule_ignored` | reads the original window after a confirmed reschedule or rebook | 8 |
| `timezone` | wrong zone or offset (UTC read as local, Boise against Reno, Perth, Anchorage, IST at +5:00, Lisbon against Dublin) | 7 |
| `other_stop` | uses another stop's slot or signature flag from the same manifest | 7 |
| `dst` | applies the clock change in the wrong direction or on the wrong date | 6 |
| `signature_threshold_ignored` | says no signature when the value is over the carrier's line | 6 |
| `signature_overclaimed` | says a signature is needed when no trigger applies | 6 |
| `clock_12_24` | misreads 12-hour against 24-hour time (12:30 AM, 14h00, 07.30, "1-3", "17-21") | 6 |
| `cutoff` | misapplies a same-day or next-day cutoff | 6 |
| `holiday_business_day` | counts a holiday or weekend as a business day, or skips a paid Sunday delivery | 6 |
| `reschedule_overread` | treats a pending, rejected or expired change request as committed | 5 |
| `adult_signature_ignored` | lets a minor, a roommate, a doorman or a safe place stand in for an adult or addressee signature | 5 |
| `adult_overclaimed` | asks for an adult signature on an item the rule does not cover (grape juice, glasses, 0.0% cider) | 3 |

## Verdict mix

The point is that no answer word or format predicts the label.

- Signature questions: the correct answer requires a signature in 12 pairs and requires none in 11 (counted by hand per row: threshold and adult-ignored rows plus one manifest row on one side; overclaimed rows plus two manifest rows on the other).
- Reschedules: the new window is right in 8 pairs, the original window in 5.
- Openings: chosen starts "Yes" 9 times and "No" 6; rejected starts "Yes" 8 times and "No" 9. The other 128 answers open with the window or date itself.
- "committed window" appears in 10 chosen and 10 rejected answers.

One lean we kept on purpose. In all 9 `eta_as_window` pairs the booked window beats the estimate, because that is the rule; the cases where a later time wins are the reschedule pairs. And in 9 of the 12 cutoff and holiday pairs the right day is the later one, because a missed cutoff or holiday pushes a date later. Three go the other way (a same-day pickup, a Friday order delivered Monday rather than Wednesday, a paid Sunday delivery).

## Check results (2026-11-01)

`toolchain/run python3 -I evalpool/check.py evalpool/out/DELIVERY_WINDOW_VERIFY_GENERAL.jsonl`: **pass**. The intent is not special to check.py; it runs the full rule set.

| Check | Limit | Result |
|---|---|---|
| Rows | | 80 |
| Unique rejected | >= 80% | 100% |
| Top rejected share | <= 2% | 1.2% |
| Longer wins / shorter wins | <= 65% | 41.2% / 56.2% |
| Naive Bayes word model (check.py) | <= 65% | 61.3% |
| Bag-of-words LR, 10-fold (shortcuts.py) | <= 65% | 56.7% |
| Words, chars, sentences, hedges, negations, numbers | <= 65% | 58.8%, 57.5%, 50.0%, 50.0%, 54.4%, 54.4% |
| Pairs with length gap over 15% | | 0 of 80 |
| Chosen longer | | 33 of 80 |
| One-sided stock phrases | 0 at 6+ pairs | 0 |
| Max prompt similarity, trigram Jaccard (check.py) | < 85% | 37% |

Kit gate (`gate_dataset` from `tools/adapterkit/float_runtime/train_adapter.py`, run in `toolchain/mlrun`): **ok**, no failures. unique_rejected_frac 1.0, top_rejected_share 0.0125, length_shortcut_acc 0.575, eval_negative_leak 0.0, surface_probe_acc 0.5333, mean length chosen 238.4 and rejected 240.8 characters.

Token fit (`answerdotai/ModernBERT-base`, the node's `### Task:` / `### Answer:` render): longest input 268 tokens (row 39), shortest 147, 0 over 512, no pair identical after truncation.

Prompt similarity (difflib ratio on NFC, whitespace-collapsed, lower-cased text): highest within the file 58.5% (rows 35 and 36, the two Ravensworth alcohol-rule rows). Highest against the 497 prompts in `evalpool/out` and `evalpool/live`: 35.3% (row 51 against `TASK_EXECUTION_QUALITY_GENERAL.jsonl` line 21). Limit 80%.

Format: UTF-8, NFC, `\n` line ends, no em or en dashes. Every chosen answer states a number.

The first build failed the word-model checks (naive Bayes at 85%, LR at 66%). The tells were plain words: chosen said "No" and "confirmed" more, rejected said "the", "a", "already", "counts as" and "block" more, and chosen cited more figures from the record. We flipped the question in 8 rows so that "Yes" is right as often as "No", moved those words onto both sides, and added record figures to the wrong answers. Which answer is right did not change in any row.

## Re-solved from the prompt alone

Ten rows drawn with `random.Random(2026)`, solved from the prompt before reading the answers: 14, 16, 29, 41, 54, 63, 65, 66, 71, 72. All ten match the chosen answer.

Two fixes came out of this. Row 14 asked "I'm leaving the flat at 13:30. Am I going to miss the window?", which could be read either way, so it now gives a time out and back. Rows 37 and 45 relied on opposite unstated rules (in one the stored UTC slot binds, in the other the local time on the confirmation), so each prompt now states which one binds.

## Limits

- No person has reviewed these pairs. The 10-row re-solve is ours, not an independent check.
- The prompts carry the record, so they are easier than live traffic, where a user often asks with no record pasted. Same trade as our other files.
- 80 rows from one contributor. The intent needs 5 contributors before the pool is used.
- Testing-half rows should stay private. Keep this file out of any public copy of the repo.

## Human review (2026-11-01)

Joel Jose reviewed every row in this file before upload. The provenance label says so: `source_kind` ends in `-human-reviewed` (`api-human-reviewed` where the facts come from a fetched public source, `synthetic-human-reviewed` for invented scenarios). The node only forces `unverified` for the exact kinds `llm`, `synthetic`, `generated` and `model`, so rows with an http(s) `source_url` are classed `attested`; that means the source is public, not that a third party checked the answers.
