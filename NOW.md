# Now

Updated 2026-10-27. Read this first in a new session.

## Where we are

- Registered and confirmed for Season II. Kickoff 2026-11-01, close 2026-12-01.
- Track: Evaluators only (`notes/DECISIONS.md`). Budget about 4 to 6 working days across November.
- Research round 1 is done: hackathon site, docs, GitHub, live testnet API, outside sources. Everything is under `research/` and `raw/`.
- Docker toolchain works (`toolchain/`). The official example module builds to 2,594 bytes with 0 imports, and the official tester runs it. It scores a correct paraphrase 0.6667, under the 0.75 self-match floor.

## What we learned that changes the plan

1. The gate, not the idea, decides everything. Most strong modules die on rank agreement (Spearman at least 0.60 against the champion on real miner answers). Being more correct than the champion is not enough if we order answers differently.
2. 86 intents have no champion yet. There the module to agree with is the default scorer (`telegraph-wasm-baseline`), whose source is public. We can measure agreement locally before registering.
3. One address holds 43 of the 45 champions. 12 champions sit at margin 1.0 and cannot be beaten, since ties lose.
4. Live answers are not clean JSON. The node rewrites each miner answer into a short paragraph with a hosted model before scoring, about 47% of those were empty in a late August sample, and ground truths are long Markdown. Test on real rows, not only on tidy fixtures.
5. Season II rules are out (2026-10-22, `research/h2-rules.md`). Evaluators share $2,000: 4 delivery awards of $300, excellence $500 and $300. Score out of 100, need 70 and at least 28/40 on measurement validity. Delivery awards go first to entries that enable the most commercial missions. Evidence must come from 2026-11-01 onward, so build now and register from November 1.

## Status by intent (2026-10-27)

| Intent | Missions | Test material | Module | Gate (local) |
|---|---|---|---|---|
| CORPORATE_REGISTRY_LOOKUP | 6 | 40 bench, 20 held-out, 35 attacks | `scoring/corp-registry/`, 73 KB | promote on all sets, 35/35 attacks held |
| CRYPTO_TRANSFER_VERIFY | 5 | 40 bench, 20 held-out, 37 attacks | paused: crate builds, scorer not written, plan in `scoring/crypto-transfer/STATUS.md` | |
| WEATHER_FORECAST_VERIFY | 5 | 40 bench, 20 held-out, 20 attacks | paused: crate builds, scorer not written, plan in `scoring/weather-verify/STATUS.md` | |

Material lives in `bench/` (see `bench/README.md`). Traffic notes: `research/*-traffic.md`.

Across all three, the default scorer barely separates right from wrong (margins 0.03 to 0.04) and most attacks beat it. Real traffic is thin: CRYPTO_TRANSFER_VERIFY has never been scored, WEATHER_FORECAST_VERIFY had 2 misrouted questions in two weeks.

## Next steps

1. PAUSED 2026-10-27 at user request. Resume by writing `src/score.rs` in `scoring/crypto-transfer/` and `scoring/weather-verify/`; each STATUS.md has the design and resume commands. The default scorer has not been measured on the weather bench set yet (run it alone, nothing else heavy alongside).
2. Rank agreement is the open risk for CORPORATE_REGISTRY_LOOKUP (0.80 on our traffic stand-in, 0.38 to 0.56 on fixture pairs). Re-measure on real converted answers if the node exposes them.
3. From 2026-11-01: register on testnet (only when the user says go), then write the H2 submission with the evidence the rules ask for.
4. Ask in Discord: how to share confidential test material with judges; prize-payment terms.

## Open questions

- Whether Season II changes the gate (thresholds, fixture source, rank agreement).
- Whether we need KYC or a specific wallet to receive prizes.
