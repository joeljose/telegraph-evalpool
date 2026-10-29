# Decisions

Newest first. Each entry says what we decided, why, and what would make us change it.

## 2026-10-07: Evaluator track only

We enter Season II in the Evaluator track (WASM scoring modules) and skip Miners and Apps & Agents.

Why:
- The pool is $10,000 for all three tracks. Season I paid $1,000 of its $5,000 to evaluators (1st $500). If Season II keeps that ratio, evaluators share about $2,000. Not income, so effort has to stay small.
- Evaluator work is what we already do: write a grader that tells right from wrong answers and cannot be gamed. Season I judged it 50% on improvement over the official script and 30% on robustness.
- Every public scoring module we could see on testnet on 2026-10-07 was rejected or withdrawn, and the official example scores a correct paraphrase 0.67, below the 0.75 bar.
- Apps & Agents needs a live product, on-chain volume, a video and a settled transaction by about 2026-11-14. Too much work for its share.

Budget: about 4 to 6 working days across November. Target 2 or 3 intents whose answers can be checked exactly.

Revisit if: the Season II evaluator rules or prize split come out very different, or mainnet rewards for evaluators get a real formula and date.

Sources: research/season1.md, research/hackathon.md, research/community.md, research/evaluator-spec.md.

## 2026-10-27: First intent is CORPORATE_REGISTRY_LOOKUP

The rules give the 4 Evaluator delivery awards first to entries that enable the most distinct commercial missions (`research/h2-rules.md`). So we ranked unclaimed intents by how many of the 15 missions name them (`research/missions.md`), then by how objectively the answer can be checked.

CORPORATE_REGISTRY_LOOKUP came first: named by 6 missions (Stablecoin, Institutional Markets, Legal, Commodities, Mining and Power, Asset Management), no champion and no registration ever (explorer registry, 2026-10-27), 20 miners. Its answers are exact fields (legal name, LEI, status, jurisdiction) that GLEIF can confirm for free.

In epoch 443 the default scorer ranked two general-purpose miners (txlens 0.689, chainsight-oracle 0.684) above the dedicated registry miner (0.626). If those top answers turn out to be wrong, that is direct evidence the default scorer does not measure correctness here, which is what the 40-point validity line rewards.

Next candidates, chosen to add missions the first one misses: CRYPTO_TRANSFER_VERIFY (adds Model Economy, Web3/DeFi, Consumer Automation) and WEATHER_FORECAST_VERIFY (adds Resources and Agriculture, Consumer Platform, Autonomous Systems). Three intents together touch 12 of the 15 missions.

## 2026-10-29: After the V2 reset, lead with evaluation material

Telegraph reset its testnet on 2026-10-27 (`research/reset-2026-10.md`). `rank_answer` modules are now refused, so `scoring/corp-registry/` cannot be registered. Judgment intents (all three of ours) now take a ModernBERT reward-model adapter: GPU training, about 574 MB, a hosted HTTPS endpoint, and a bond in MACHINA.

The user chose to put evaluation material first: signed JSONL rows of question, better answer and worse answer, uploaded to the pool. Why:
- The H2 Evaluator track already accepts "evaluation material" alone.
- 70% of each intent's Evaluator emission goes to material contributors.
- It is what our bench sets already are, and it is the same skill as the day job.
- No GPU, no hosting, no bond.

The catch: an intent's rows are only used once 5 different contributors have material in it. Our three intents had 0 on 2026-10-29. So we also target intents whose pools are already live (6 seeded on 2026-10-28), where rows are used straight away.

The hand-written scorers stay useful: they generate and check better/worse pairs. An adapter for one intent stays a possible later step.

Revisit if: Telegraph seeds our three intents, the rules for material change, or the 5-contributor rule turns out to block everything we upload.
