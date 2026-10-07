# Now

Updated 2026-10-07. Read this first in a new session.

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
5. Season II rules for the Evaluator track are not published yet. Season I judged evaluators 50% improvement over the official script, 30% robustness and code quality, 20% engagement on X and in the community, picked by the core team.

## Target shortlist (from `research/intents.md`)

1. EVENT_OUTCOME_RESOLUTION
2. VULNERABILITY_TRIAGE
3. ONCHAIN_METRIC_VERIFY
4. DNS_RECORD_LOOKUP
5. CROSS_CHAIN_STATE_VERIFY

None has a champion as of 2026-10-07. Re-check before building: unclaimed intents get claimed fast.

## Next steps

1. Bring a gate emulator into `tools/gate/` (touchstone `tsc`, MIT, Go with wazero) and build the default scorer, so we can run the full gate locally inside Docker.
2. Collect real rows (question, ground truth, converted answer) per target intent from the public API into fixtures.
3. Build the first module for the top intent. Measure self-match, margin, spread and Spearman against the default scorer locally.
4. Register on testnet only after the user says go. Registration is public and spends testnet gas.
5. Watch Discord and X for the Season II evaluator rules and prize split. Update `research/hackathon.md` and this file when they land.

## Open questions

- Season II evaluator judging criteria and prize split.
- Whether Season II changes the gate (thresholds, fixture source, rank agreement).
- Whether we need KYC or a specific wallet to receive prizes.
