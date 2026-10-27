# Season II official rules (published 2026-10-22)

Source: https://hackathon.telegraphprotocol.com/rules, fetched 2026-10-27, saved as `raw/site/rules-2026-10-27.md`. Also four emails from info@telegraphprotocol.com between 2026-10-21 and 2026-10-26.

These replace the guesses in `research/hackathon.md` wherever they disagree.

## Money

The rules page says $10,000 for H2. The emails since 2026-10-21 all say "$15,000 in prizes, 29 prize places". The page's own table adds up to $10,000 and the page is the official rules, so we trust $10,000. The extra $5,000 in the emails is not explained anywhere we can find. Worth one question in Discord.

| Pot | Amount | How it is paid |
|---|---|---|
| Apps & Agents | $3,000 | 8 delivery awards of $225, plus excellence 1st $700, 2nd $350, 3rd $150 |
| Miners / Providers | $2,000 | 4 delivery awards of $300, plus excellence 1st $500, 2nd $300 |
| **Evaluators** | **$2,000** | **4 delivery awards of $300, plus excellence 1st $500, 2nd $300** |
| December challenges | $3,000 | separate challenges announced after Dec 1, own rules |

That is 8 + 3 + 4 + 2 + 4 + 2 = 23 places in the main competition, plus the December ones. The emails' "29" probably counts December too (4 + 2 = 6 more).

So a single evaluator entry can win at most $300 (delivery) and possibly $500 (excellence) on top, if both can be held at once. The rules do not say whether one group can take a delivery award and an excellence award in the same track. Another question for Discord.

## Dates

- Competition: 2026-11-01 to 2026-12-01, final deadline 2026-12-01 23:59 UTC. Entries go through the H2 website.
- 2026-11-14 milestone: for Apps, a check-in to catch integration problems. Not a deadline for Evaluators.
- After the deadline: notices to participants, 72 hours to appeal a factual mistake, then final results.

## Can we start before November 1?

Yes for building. "You can prepare, reuse your own code, and adapt open-source projects that allow it. Follow their licenses and disclose major reused components."

No for evidence. "H2-specific activity and transaction evidence must come from the event period." So a module registered on testnet in October does not count as H2 evidence. Build and test locally now; register from 2026-11-01.

## What every entry must show

1. Something working. For us: "a valid Evaluator contribution".
2. A real Telegraph integration, with genuine evidence for any claim about registration, rankings or rewards.
3. Repeatable results: instructions that let reviewers try new inputs and reasonable error cases.
4. Safe handling, including "protection of ... confidential evaluation material".
5. Accurate claims: say which network was used and what was actually verified.

## The Evaluator track

What to submit: "An evaluation adapter, evaluation material, or both, that helps measure intelligence quality for an Intent." An adapter is the scoring module. Evaluation material is the test set: questions, reference answers, good and bad answers.

Track rules, verbatim:
- "Submit an adapter, evaluation material, or both, with a sound, repeatable way to measure quality. Judges will check correctness, robustness, fit with Telegraph's evaluation pipeline, useful coverage, and documentation."
- "If an evaluation baseline exists, show a fair comparison; for a new or underserved Intent, show credible new tests and reference quality. You may share confidential test material with judges securely."
- "Don't claim Canonical status, a finalized ranking change, or paid material use without network evidence."

### Score (out of 100; need 70 overall and at least 28 on the first line)

| Points | Criterion |
|---|---|
| 40 (min 28) | Valid measurements, ability to distinguish quality, and baseline evidence |
| 20 | Integrity and resistance to manipulation |
| 15 | Repeatable results and protocol compatibility |
| 20 | Useful coverage and demonstrated improvement |
| 5 | Documentation and integration |

Notes from the page: judges test with "repeatable methods, appropriate unseen examples, and credible reference answers". Useful work includes better accuracy, telling better Providers apart, more reliable evaluation, better reference material, or "coverage for an underserved Intent". "A result that confirms an existing ranking can still be valuable."

### How the 4 delivery awards are chosen

Judges pick the set of four qualifying groups that, in this order:
1. enables the most distinct commercial missions,
2. enables, unblocks or improves the most distinct H2 app workflows,
3. meets the most independently verified missing mission-critical Intent needs,
4. has the strongest combined technical quality.

Ties go to proven measurement improvement or valuable new coverage, then the validity score, then a witnessed draw. Each group wins at most one delivery award per track. "Each claimed Intent must pass its own relevant tests."

### Excellence awards

Ranked by total score. Ties go to the main technical score (the 40-point line), then to independently repeatable proof.

## What this changes for us

1. Holding a champion slot is not the prize. The judges score measurement quality, anti-gaming and coverage. X engagement is gone. This suits the way we already work.
2. Pick intents by mission, not by miner count. Delivery awards go first to entries that enable the most distinct commercial missions. Our intent shortlist has to be re-ranked against `research/missions.md`: which intents do the 15 missions actually need?
3. Evaluation material counts on its own. A good test set for an underserved intent (questions, reference answers, graded good and bad answers) is a valid entry. That is our day job.
4. Integrity is 20 points. A short written attack report (what a dishonest miner would try, and what our module does about it) is worth building in from the start.
5. Do not register anything before 2026-11-01.

## Open questions for Discord

- $10,000 on the rules page or $15,000 in the emails?
- Can one group take both a delivery and an excellence award in the Evaluator track?
- How do we share confidential test material "securely"?
- When will the prize-payment terms (countries, KYC, payout method) be published? The rules say before the competition opens.
