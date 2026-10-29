# Evaluation-pool rows for two live intents

Two files of 60 preference pairs each, ready to sign and upload from 2026-11-01:

- `CONTRACT_OBLIGATION_AUDIT_GENERAL.jsonl`
- `TASK_EXECUTION_QUALITY_GENERAL.jsonl`

Nothing here has been uploaded or signed. `check.py` validates both files; `REVIEW.md` has a one-line rationale for 10 sampled pairs per intent so a person can audit quality quickly.

## The pools on 2026-10-29

Measured with `GET https://devnode.telegraphprotocol.com/api/evalpool/status?intent_id=<INTENT>` on 2026-10-29, saved as `raw/api/evalpool_status_live_intents_2026-10-29.jsonl`. Current epoch was 1320.

| Intent | Eligible | Rejected | Contributors (eligible) | Active snapshot from epoch | Missions naming it |
|---|---|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 72 | 48 | 10 (6) | 973 | 5 |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 78 | 48 | 11 (7) | 1101 | 3 |
| LLM_OUTPUT_EVALUATION_GENERAL | 72 | 48 | 10 (6) | 973 | 3 |
| CODE_REVIEW_GENERAL | 70 | 0 | 10 (10) | 935 | 2 |
| CUSTOMER_TICKET_RESOLUTION_GENERAL | 72 | 48 | 10 (6) | 973 | see `research/missions.md` |
| THREAT_INTELLIGENCE_INDICATOR | 123 | 0 | 5 (5) | 1043 | see `research/missions.md` |

Mission counts are from the intent tables in `research/missions.md`. All six already have at least 5 eligible contributors, which is the minimum before an intent's questions are used (`raw/docs-2026-10-29/scoring/contribute-evaluation-data.md`). So rows we add are frozen at the next epoch rollover after upload and used from the epoch after that. Nothing waits on other contributors.

## Why these two

**TASK_EXECUTION_QUALITY_GENERAL** is named by 5 missions, more than any other live pool. Its description (`raw/api/engine_intents_2026-10-29.json`) is "an agent or job's actual output together with the task it was given ... how well it was executed against a rubric or an expected schema". That is the easiest kind of judgment to make objective: the spec is in the prompt, the output is in the prompt, and the grader either finds the broken requirement or does not. A dropped page in a crawl, a `find` without `-maxdepth`, a 5xx count that misses the last line. An expert can defend every chosen answer by pointing at the spec.

**CONTRACT_OBLIGATION_AUDIT_GENERAL** is named by 3 missions and has the newest active snapshot (epoch 1101), so its pool is still being built. Obligation audits have hard anchors too: a deadline computed from the clause, an amount computed from a formula, a condition that is or is not met. Most of our pairs turn on one of those, so the better answer is the one that gets the date or the number right, not the one that sounds more lawyerly.

The other four were weaker fits for material we can defend:

- LLM_OUTPUT_EVALUATION_GENERAL (3 missions) judges factual fidelity and citation support. Credible reference answers need real sources we would have to verify claim by claim. Doable later, slower to get right.
- CODE_REVIEW_GENERAL (2 missions) is defined as an opinion on "design, maintainability, readability or architectural fit". Mechanical faults belong to CODE_PATCH_VERIFY_GENERAL. Opinion pairs are harder to make clearly one-sided.
- CUSTOMER_TICKET_RESOLUTION_GENERAL resolutions depend on company policy, which is the part judges would argue about.
- THREAT_INTELLIGENCE_INDICATOR is a hybrid intent; its checkable part wants truth sources, not pairs.

## How the rows are built

Every row is `{"prompt","chosen","rejected","label_kind":"preference_pair","provenance":{"source_kind":"TODO_CHOOSE","source_url":...}}`.

Each prompt is self-contained: the clause or task spec, the facts or the agent's output, and the question. The adapter only sees prompt plus answer, so nothing refers outside the row.

What varies across the 60 contract prompts: SaaS terms, an SLA, a DPA, a subcontract, commercial and residential leases, an offer letter, a statement of work, a credit agreement, an NDA, supply, franchise, grant, purchase order, escrow, earn-out, royalty audit, publishing, construction, creator, cloud commit, staffing, warranty, LLC capital calls, a clinical trial, ROFR, settlement, carriage, hotel attrition, web development acceptance, translation, telecom and lease reconciliation. Questions range from "is this termination effective" to "list every obligation and deadline".

The 60 task prompts cover JSON schema extraction, SQL, summaries with word limits, code with tests, email drafting across time zones, unit and currency conversion, agent booking traces, label sets, date parsing, deduplication, sorting, shell commands, git sessions, translation placeholders, PII redaction, log counts, cron, pagination, rate limits, idempotency, scope violations, YAML and Dockerfile changes, citations, spreadsheet formulas, meeting notes, ticket routing, migrations, backups, research briefs, policy-bound replies, platform character limits, OCR forms, refactors, alt text, Kubernetes quantities, batch renames, scheduling and scraping.

How the wrong answers are wrong. None is a strawman. Each makes a mistake a careful reviewer could make:

- approves broken work (the leap year function that passes the three tests it was given and fails 2000);
- misses a deadline or a condition (a credit claim two days late, a notice requirement on one of two months);
- invents a term (an export duty, a "business days" reading, a 0.5% migration tolerance);
- does the arithmetic on the wrong base (liquidated damages on the whole PO instead of the late line);
- finds a problem that is not there, or the wrong one (fails a correct cron line, flags `GROUP BY name` and misses the WHERE clause that empties the LEFT JOIN).

In about one pair in five (14 task pairs, roughly 10 contract pairs) the correct answer is the lenient one: the work is fine, the payment was on time, the reviewer is wrong. That is deliberate. If "the stricter answer wins" were always true, a model could learn that instead of judging.

Dates and numbers in the chosen answers were checked by hand, and the ones easy to get wrong (day counts across months, business days, word and character counts) were recomputed with a script before the final build.

## Sources

20 contract rows (lines 1 to 20 of the contract file) quote clauses from Common Paper's standard agreements, published under CC BY 4.0. Their `source_url` points at the clause text:

- Cloud Service Agreement: https://github.com/CommonPaper/CSA/blob/main/CSA.md
- Service Level Agreement: https://github.com/CommonPaper/SLA/blob/main/sla.md
- Data Processing Agreement: https://github.com/CommonPaper/DPA/blob/main/DPA.md

The URL supports the clause text only. The fact patterns and both answers are ours. The other 40 contract rows and all 60 task rows are original scenarios written in the style of common clause types and common agent tasks, with no public source, so `source_url` is `null`. Company names, people and numbers in them are made up.

## `source_kind`: you choose

Every row carries `"source_kind": "TODO_CHOOSE"`. The node turns provenance into a class (`raw/docs-2026-10-29/scoring/contribute-evaluation-data.md`): a row with an http(s) `source_url` is `attested`; a row whose `source_kind` is `llm`, `synthetic`, `generated` or `model` is always `unverified`; anything else is `unverified`.

These rows were drafted with tooling and assembled into JSONL by a script, so `human` would overstate it. Honest options:

1. `synthetic` on every row. Accurate for how the text was produced. Every row becomes `unverified`, including the 20 with URLs.
2. A plain description such as `expert_curated` or `authored_scenario`, but only if you have read and stand behind each pair. The 20 Common Paper rows would be `attested` because of their URL, the rest `unverified`. Note that `attested` here would mean "the clause is public", not "the answers were checked by a third party".
3. Drop `provenance` from the 100 rows that have no URL, and use one of the above for the 20 that do.

We do not know whether judges or the node weigh `attested` above `unverified` in sampling. The docs only say the class is recorded.

## Check results

Run with `toolchain/run python3 evalpool/live/check.py` on 2026-10-29. Both files pass.

| Check | Limit | Contracts | Tasks |
|---|---|---|---|
| Rows | | 60 | 60 |
| Prompt length (chars, after NFC and whitespace collapse) | 16 to 16,000 | 426 to 954 | 163 to 881 |
| Answer length | 8 to 32,000 | 256 to 787 | 282 to 592 |
| Largest row | under 64 KiB | 2.5 KB | 2.2 KB |
| Control characters, invalid UTF-8, chosen equal to rejected, duplicate prompts | none | none | none |
| Highest prompt trigram Jaccard (near-duplicate) | under 0.85 | 0.49 | 0.30 |
| Unique rejected answers | at least 80% | 100% | 100% |
| Longer answer is the chosen one | 35% to 65% | 38% | 43% |
| Answer-only word model, single answers | at most 65% | 64.8% | 62.0% |
| Answer-only word model, pairwise (warning only) | | 73.7% | 72.7% |

Near-duplicate method: lowercase the normalised prompt, take the set of overlapping 3-character substrings, compare every pair in the file by Jaccard similarity. The node does not publish its own measure, and it compares against the whole pool, which we cannot see. Our prompts are long and specific, so a collision with someone else's row is unlikely but not ruled out.

The word-model check is our stand-in for the "surface style" rule in `raw/docs-2026-10-29/scoring/train-a-scoring-adapter.md`: a naive Bayes model over word counts that never sees the prompt, cross-validated. `check.py` explains the details.

## Weak spots

**Style still leaks.** A word-count model that never sees the question labels a single answer as better or worse 64.8% of the time on the contract file, just under the 65% gate, and picks the right answer within a pair 74% of the time. The first draft scored 80% to 88% pairwise. We brought it down by rewriting about 20 task answers so the wrong one is strict rather than lenient, and by adding sentences to many rejected answers in the same clause-citing voice as the chosen ones. Some of those rejected answers now read a little padded. The remaining signal is that correct answers compute more dates and use more negations ("not late", "does not apply"), which is partly real: being right about a contract often means saying what it does not say. An adapter could still learn some of that as a shortcut. More rows, and a second writer for some of them, would help more than more tuning.

Other limits worth knowing:

- Some legal questions depend on jurisdiction (security deposit rules, whether a late reconciliation forfeits the claim). The chosen answers flag that where it matters, but they are written to the contract text, not to a specific state's law.
- Everything is in English and set in US, UK or EU business contexts.
- 60 rows per intent is a modest share of a pool that already holds 72 and 78 eligible rows. It is enough to matter in a sample that draws evenly across contributors, not enough to move an intent on its own.

## Before uploading

- Wait until 2026-11-01. The H2 rules say evidence must come from the event period (`research/h2-rules.md`).
- Rows land in either the testing half or the ranking half, and the node picks which. Testing-half rows are meant to stay hidden from miners and module authors. If this repo is or becomes public, these files leak the test material. Keep `evalpool/live/` out of any public copy, and share it with judges privately if they ask.
- Pick `source_kind`, then re-run `check.py`.
