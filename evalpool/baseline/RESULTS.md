# Baseline results

Measured 2026-11-01 on the five files we uploaded that day, with `toolchain/mlrun python -I evalpool/baseline/run.py` (RTX 4050, 6 GB, about 3 minutes). Per-pair scores are in `results.json`.

## What was measured

| Column | Meaning |
|---|---|
| Kit gate | The dataset gate in Telegraph's own adapter kit (`tools/adapterkit`, commit `1ed063e`, unmodified). Training refuses data that fails it. |
| Longer | How often "pick the longer answer" is right. 50% means length tells nothing. |
| Words | Our 10-fold bag-of-words model on the two answers, prompt hidden (`evalpool/shortcuts.py`). |
| Over 512 | Pairs whose rendered input is longer than the 512 ModernBERT tokens the node scores. |
| 0.6B, 1.7B | Zero-shot accuracy of two public reward models, Skywork-Reward-V2-Qwen3-0.6B and -1.7B: how often each scores the better answer above the worse one. 95% Wilson interval in brackets. |

Telegraph's own adapter weights are not public, by design (`raw/docs-2026-10-29/scoring/train-a-scoring-adapter.md`, "Public build inputs"), so we do not use them. The public reward models stand in for "a capable general-purpose judge".

## Numbers

| Intent | Pairs | Kit gate | Longer | Words | Over 512 | 0.6B | 1.7B |
|---|---|---|---|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 60 | pass | 50% | 59% | 0 | 68% (56 to 79) | 80% (68 to 88) |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 60 | pass | 50% | 53% | 0 | 83% (72 to 91) | 80% (68 to 88) |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 60 | pass | 48% | 48% | 1 | 88% (78 to 94) | 92% (82 to 96) |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 60 | pass | 51% | 54% | 19 | 70% (58 to 80) | 75% (63 to 84) |
| WEATHER_FORECAST_VERIFY_GENERAL | 68 | **fail** | 47% | 56% | 0 | 82% (72 to 90) | 94% (86 to 98) |
| QUESTION_ANSWERING_GENERAL (new, 2026-11-01) | 91 | pass | 51% | 64% | 0 | 87% (78 to 92) | 96% (89 to 98) |
| LIQUIDITY_DEPTH_VERIFY_GENERAL (new) | 80 | pass | 53% | 61% | 0 | 65% (54 to 75) | 76% (66 to 84) |
| DELIVERY_WINDOW_VERIFY_GENERAL (new) | 80 | pass | 42% | 57% | 0 | 71% (61 to 80) | 81% (71 to 88) |

The three new files were added the same day. Question answering is easy for a general judge (the passage holds the answer); liquidity depth is the hardest set we have, because the judge has to walk an order book.

## What it says

1. **The pairs carry a real signal.** Answer-only shortcuts sit near chance (47% to 59%), while judges that read the question do far better (68% to 94%). The difference has to come from the question and the facts, which is what an adapter should learn.
2. **They are not trivial.** Even the 1.7B model misses 1 in 4 crypto pairs and 1 in 5 task and contract pairs. Those misses are where training on our material can show an improvement.
3. **Bigger judge, better score, on 4 of 5 files.** That is what a valid quality measure should show. Contracts are the exception (83% then 80%, inside the noise).
4. **Weather fails the kit's surface probe at 66%** (limit 65%; five seeds gave 60%, 65%, 70%, 70%, 65%). The tell is the verdict words: "did not verify" appears in 28 rejected answers against 15 chosen, and "verified" in 53 chosen against 42 rejected. Most real forecasts in our sample verified, so the wrong answer is more often the one that says they did not. The node admitted the rows anyway; it only matters for an adapter trained on this file alone. Fix: add pairs where the correct verdict is "did not verify" and the wrong answer claims it verified.
5. **19 crypto pairs are longer than 512 tokens.** The node cuts the end off. In none of them are the two cut inputs identical, so each pair can still be judged, but the last fact lines are lost. Shorter crypto prompts would be safer.

## Pairs both public models got wrong

Worth a second human look: either the pair is hard, which is good, or the label is wrong.

| Intent | Lines |
|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 2, 8, 12, 13, 17, 23, 26, 29, 36, 53 |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 5, 7, 16, 42, 55 |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 6, 25, 48 |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 1, 8, 12, 13, 18, 21, 25, 33, 41, 47, 53, 56, 57 |
| WEATHER_FORECAST_VERIFY_GENERAL | 5, 21, 53, 63 |

## Limits

- 60 pairs per file gives intervals about 20 points wide. Differences of a few points mean nothing.
- The reward models read the prompt through their own chat template, not the node's `### Task:` render, and are not limited to 512 tokens.
- Zero-shot accuracy is a baseline for a general judge, not for Telegraph's current adapter, which we cannot see.

## Audit of the 35 pairs both models got wrong (2026-11-01)

Each pair was re-solved from the prompt alone, every date, sum, unit conversion and amount recomputed, and the three Common Paper clauses on contract lines 5, 7 and 16 compared word for word with the source. Corporate records were checked against `bench/sources/gleif_records_2026-10-27.json`, weather readings against `bench/sources/open_meteo_weather_verify_2026-10-27.json`.

**Result: 0 of 35 mislabelled.** Every chosen answer is the right one. So the misses are hard pairs, not label noise.

Minor flaws in a chosen answer, none of which changes the verdict:

| File | Line | Flaw |
|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | 53 | Says a tap line is needed when the prompt does not say the formula is outside homebrew-core. |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 7 | Assumes the vendor produced more than the subpoena required, a fact the prompt does not state. |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 13, 25, 57 | Failed transaction given only as a JSON `status` field, with no plain "No, nothing moved". |
| WEATHER_FORECAST_VERIFY_GENERAL | 21 | Says the forecast "had 0.0 mm" where the prompt only says a dry day (the source does show 0.0 mm). |

These rows are already in the pool and an upload cannot replace them (the first upload of a prompt keeps it), so the files stay as uploaded and the flaws are recorded here.

Why the models miss them, by pattern:

- **The wrong answer is kinder.** In 8 of the 10 task pairs the rejected answer gives the higher, more lenient score in the same confident voice, often backed by a made-up rule ("label match ignores case", "most i18n libraries are case-insensitive").
- **Look-alike entities.** Corporate misses pick a sibling company listed first with a near-identical name (Payward Ventures for Payward, HSBC UK Bank for HSBC Bank, the Monaco record for a UK company number).
- **Arithmetic the model does not do.** A 4.6 C miss, mph against km/h, F against C, the rain allowance of half the observed amount, "consecutive" days.
- **Crypto digits and addresses.** Amounts off by a factor of ten in an 18-digit raw value, a recipient that differs from the claimed one, a false "Yes" on a reverted transaction.
- **Crypto format.** In 10 of the 13 crypto misses the chosen answer is terse JSON or key=value lines and the rejected one is a fluent sentence. Across the other 47 crypto rows that split occurs in only 4. A prose-loving judge loses those pairs by default, and format is a weak tell. New crypto rows should render both sides in the same format, as weather already does.

These are the failure modes the material is meant to train out, so they belong in the entry as evidence of what the pairs measure.
