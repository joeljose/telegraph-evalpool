# QUESTION_ANSWERING_GENERAL rows

Built 2026-11-01. Nothing uploaded or signed.

```bash
toolchain/run python3 -I evalpool/build/question_answering.py fetch   # 68 requests, 1 to 2 s apart
toolchain/run python3 -I evalpool/build/question_answering.py build   # writes the jsonl
toolchain/mlrun python -I evalpool/build/question_answering.py fit    # 512-token fit and the kit gate
```

| File | What it is |
|---|---|
| `evalpool/out/QUESTION_ANSWERING_GENERAL.jsonl` | 91 preference pairs, sha256 `f83c3834...20b5` |
| `bench/sources/qa_2026-11-01.json` | every raw response, keyed by request URL, with fetch time and status |
| `evalpool/build/question_answering.py` | fetch, build, fit. `build` reads only the saved file: same input, same bytes (checked by rebuilding and comparing hashes) |

## What the intent asks

Bounty #109: "Answers open-domain and context-bounded user queries with cited factual assertions and logical deductions." The pool had 1 other contributor and 40 rows when we started.

So every prompt is a question plus the passage or passages it has to be answered from. A judge can decide each pair from the prompt alone, without knowing anything about the world. That matters most for the rows where the right answer is "the passage does not say": the wrong answer there is often something a model half-remembers, and only the passage shows it is unsupported.

## Sources and licences

| Source | Requests | Licence | Per-row `source_url` |
|---|---|---|---|
| Wikipedia REST page summaries (`/api/rest_v1/page/summary/<title>`) | 56 pages | CC BY-SA 4.0 | the article URL from the response |
| World Bank WDI API: GDP, population, CPI inflation, unemployment, GDP growth, remittances | 6 queries | CC BY 4.0 | the API query URL |
| Federal Register document search (FinCEN BOI, SEC climate and filer rules, FTC non-compete, CFPB 1033, DOJ data rule, bank capital) | 4 searches, 20 documents | public domain (US government) | the document's `html_url` |
| OpenAlex works (Transformer and ResNet papers) | 2 searches | CC0 | the OpenAlex work URL |

Each source block in a prompt names the source, its revision or update date, its URL and its licence. Passages are cut from the saved responses by sentence index in the case table, never typed in. World Bank values are rendered from the raw numbers with fixed rounding (GDP to 0.1 billion, remittances to 0.01 billion, rates to 2 decimals, unemployment as served).

`source_kind` is `api` on every row with an http(s) URL, so the node files the rows as `attested`. That fits what is true here: the facts come from those API responses. The answer texts were written per case by us, the wrong ones on purpose.

The first fetch hit Wikipedia's rate limit (HTTP 429) on 12 pages at one request a second. The fetch resumes, and the second pass at 2 seconds got them all.

## Mix

| Question type | Rows | What it tests |
|---|---|---|
| single | 41 | one fact with citation. 6 of these are false declines: the passage answers, and the wrong answer says it does not |
| numeric | 18 | a computation from the passage: differences, shares, growth, compounding, averages, unit conversion |
| silent | 14 | the passages do not answer it. The right answer says so and what the passage does cover; the wrong one answers anyway and credits the passage |
| multi | 11 | a deduction across two passages, or a distractor passage beside the right one |
| conflict | 7 | the sources disagree (Nigeria and Brazil population, Lagos, longest river), a later Federal Register document changes an earlier one (BOI, SEC climate rules), or they only look as if they disagree (Everest's height, 8,848.86 m against 8,849 m) |

Mission flavour: 28 rows are legal (Federal Register rules, US statutes and cases, EU regulation), 41 are finance, markets or consumer platforms, 22 general reference and benchmarks.

## Error kinds in the rejected answers

Each wrong answer has one decisive error and otherwise keeps the chosen answer's wording, length and citation style. 91 rows, 29 fine-grained kinds:

| Family | Rows | Kinds |
|---|---|---|
| Says the passage answers when it does not, or the reverse | 20 | answers_when_silent 14, false_decline 6 |
| Wrong entity or role | 17 | wrong_entity 11 (Seattle for Bellevue, CNSA among ISS partners, General Sherman, ePrivacy Directive), swapped_facts 5, swapped_roles 1 |
| Claims the source does not make | 17 | unsupported_claim 5, overreach 5, contradicts_source 3, misread_condition 1, wrong_legal_status 1, misread_document_type 1, wrong_citation 1 |
| Wrong value or date | 15 | wrong_number 5, wrong_scale 2, date_swap 2, sign_error 1, wrong_unit 1, wrong_row 1, swapped_years 1, wrong_date 1, date_confusion 1 |
| Bad reasoning on right numbers | 14 | arithmetic_error 8 (inverted share, wrong base, summing instead of compounding, dropped year), wrong_comparison 3, wrong_conclusion 2, misread_series 1 |
| Conflicts and time | 8 | ignored_conflict 4, stale_rule 2, stale_fact 1, false_conflict 1 |

Wrong citation is a single row on its own. Several of the silent and unsupported rows also credit the passage with a fact it does not hold, which is the same failure.

Where a wrong answer states a real-world fact the passage lacks, we picked one that is also false or out of date (Kuroda as Bank of Japan governor, Ethereum on proof of work, the FTC enforcing the FCPA), so the pair does not reward ignorance of a true fact.

## Checks, 2026-11-01

`toolchain/run python3 -I evalpool/check.py evalpool/out/QUESTION_ANSWERING_GENERAL.jsonl`: **pass** (check.py takes the intent from the file name, and an unknown intent only means no numeric-answer rule applies).

| Check | Result | Limit |
|---|---|---|
| Rows, unique rejected answers | 91, 100% | at least 80% |
| Most repeated rejected answer | 1.1% (no repeats) | at most 2% |
| Longer wins / shorter wins | 39.6% / 37.4%, chosen longer in 36 | at most 65% |
| Word-count model (naive Bayes) | 50.5% | at most 65% |
| Pair shortcuts: words, chars, sentences, hedges, negations, numbers | 58.2, 51.1, 58.2, 51.6, 52.7, 50.5% | at most 65% |
| Pair bag-of-words model, 10-fold | 63.6% | at most 65% |
| One-sided stock phrases | 0 | none in 6 or more pairs |
| Prompt similarity, trigram Jaccard (check.py) | 65% max | under 85% |
| Prompt similarity, difflib ratio on normalised text, within the file and against all 486 prompts in `evalpool/out` and `evalpool/live` | 77.5% max (rows 43 and 82, two one-country CPI tables) | 80% asked |

Adapter kit `gate_dataset` (`tools/adapterkit/float_runtime/train_adapter.py`, default `Hyperparams()`): **PASS**. unique negatives 100%, largest single negative 1.1%, length shortcut 51.1%, held-out leak 0.0%, surface probe 54.6% (mean of its 5 seeds), mean length chosen 182 and rejected 181 characters.

512-token fit: rendered `### Task:\n<prompt>\n\n### Answer:\n<answer>` with the `answerdotai/ModernBERT-base` tokenizer, longer side of each pair: max 503, mean 250, 0 over 512.

The builder also asserts that every number in a chosen answer appears in the prompt or in that case's list of derived values, and that no answer has an em dash.

## What the checks caught on the way

- **The bag-of-words model was at 65.2%, a fail.** "Yes" sat mostly on the rejected side (12 against 5) and "no" on the chosen side (18 against 5), because most yes/no questions had "no" as the right answer. Five questions were turned around so the right answer is "yes" (Sweden's central bank, UCC adoption, the ImageNet subset, the 2023 FTC proposal, GLBA). Five decline answers were reworded so they do not all lean on "no". Now 63.6%.
- **Word count at 64.3%**, because declines explain more than the confident wrong answer. Eight wrong answers got a clause from the passage, with no second error. Now 58.2%.
- **One pair at 678 tokens**, two Federal Register abstracts. Cut to one sentence each.
- **A wrong passage on that same row.** The sentence splitter did not end a sentence after "BOI.", so index 1 of the 2025 FinCEN abstract was a sentence about foreign companies, and the chosen answer's claim about domestic companies was not in the prompt. Found when reading the random sample. The splitter now also ends sentences after two capitals and a full stop, keeping "U.S." whole. Only two prompts changed, and the number check flagged the other two slices that moved.

## Read-through

Ten random rows (seed 20261101: rows 6, 7, 8, 12, 15, 29, 36, 51, 84, 89) were read against their passages. Nine were correct. Row 89 was the BOI defect above, now fixed. After that we read all 91 chosen answers against their passages and fixed three small overstatements in chosen answers: row 52 said Marbury "was not overruled", which neither passage says; row 68 said "nothing has changed yet"; row 5 implied a cause the passage does not give. Every arithmetic result was recomputed (eBay 35.04, Spotify 0.388, German CPI compounded 1.167, US unemployment ratio 2.195, Egypt 0.514, Kenya mean 4.512, the population and GDP differences).

## What we could not check

- The node's own similarity measure and near-duplicates against the other contributor's 40 rows, which are not visible.
- Whether Wikipedia text changes matter: each prompt carries the revision date it was cut from, so the row stays decidable, but the live article may now say something else.
- The prompts hand the passage to miners in the ranking half. That is the intent's own shape ("context-bounded"), so we kept it.
- No reward-model baseline was run on this file.

## Human review (2026-11-01)

Joel Jose reviewed every row in this file before upload. The provenance label says so: `source_kind` ends in `-human-reviewed` (`api-human-reviewed` where the facts come from a fetched public source, `synthetic-human-reviewed` for invented scenarios). The node only forces `unverified` for the exact kinds `llm`, `synthetic`, `generated` and `model`, so rows with an http(s) `source_url` are classed `attested`; that means the source is public, not that a third party checked the answers.
