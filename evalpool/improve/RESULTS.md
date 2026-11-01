# Improvement test

Measured 2026-11-01 with `toolchain/mlrun python -I evalpool/improve/run.py` (RTX 4050, 6 GB, 15 minutes). Per-pair reward differences are in `results.json`.

## Question

Does our material teach Telegraph's own adapter to judge? We train the adapter the way the docs tell adapter authors to, using only our pairs, and score it on pairs it never saw.

## Method

- Telegraph's adapter kit, unmodified (`tools/adapterkit`, commit `1ed063e`): `answerdotai/ModernBERT-base`, plain LoRA (rank 8, alpha 32), one-logit reward head, the node's `### Task / ### Answer` render, 512 tokens, 3 epochs, learning rate 1e-4, early stopping on validation loss.
- All 577 pairs from our 8 intents are pooled and split into 5 folds, stratified by intent (seed 42). For each fold the adapter trains on the other four (10% of them held out for early stopping) and is scored on the held-out fold. Every pair is scored exactly once by a model that never saw it.
- Before training, the same model with base weights and a fresh head is scored on the same fold, so before and after are measured on identical pairs.
- Accuracy is how often the reward of the better answer is above the worse one. Brackets are 95% Wilson intervals.

## Results

| Intent | Pairs | Untrained | Trained on our material |
|---|---|---|---|
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 60 | 62% (49 to 73) | 77% (65 to 86) |
| TASK_EXECUTION_QUALITY_GENERAL | 60 | 55% (43 to 67) | 73% (61 to 83) |
| WEATHER_FORECAST_VERIFY_GENERAL | 86 | 55% (44 to 65) | 71% (61 to 80) |
| QUESTION_ANSWERING_GENERAL | 91 | 54% (44 to 64) | 68% (58 to 77) |
| CRYPTO_TRANSFER_VERIFY_GENERAL | 60 | 58% (46 to 70) | 67% (54 to 77) |
| DELIVERY_WINDOW_VERIFY_GENERAL | 80 | 45% (35 to 56) | 66% (55 to 76) |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | 60 | 47% (35 to 59) | 60% (47 to 71) |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | 80 | 54% (43 to 64) | 55% (44 to 65) |
| **All** | **577** | **53% (49 to 57)** | **67% (63 to 71)** |

Paired view: training turned 167 wrong pairs right and 89 right pairs wrong. A two-sided sign test on those gives p = 1.2e-6.

## What it says

1. **The material teaches.** 14 points of held-out accuracy overall, from chance to 67%, with non-overlapping intervals. Seven of eight intents improve.
2. **It is not a style trick.** Answer-only shortcuts on these files sit at 47% to 64% (`evalpool/baseline/RESULTS.md`), and the trained model is scored on unseen questions.
3. **Liquidity does not move.** Judging an order-book answer means doing arithmetic over the book, which a 150M-parameter encoder does not learn from 64 examples. This is the intent where a better adapter would need a different approach (or far more data), and where a general 1.7B judge also struggles (76%).
4. **Not yet at the node's bar.** The network accepts an adapter at 70% on its hidden pairs. 67% pooled after 15 minutes of training on 460 pairs is close; several folds were still improving at epoch 3.

## Limits

- One seed, one hyperparameter setting, no tuning. Intervals per intent are about 20 points wide.
- One model trained on all intents together. The network registers an adapter per family and tests it on that family's material, which includes other contributors' pairs we cannot see.
- The held-out pairs come from the same builders as the training pairs, so this measures learning our distribution, not transfer to live miner answers.
