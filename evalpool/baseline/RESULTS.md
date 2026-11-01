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
