# Local gate

`tsc/` is a copy of the `tools/tsc` gate emulator from https://github.com/RaYYeR220/touchstone (MIT, licence in `tsc/LICENSE`), taken on 2026-10-07. It loads a module with wazero the way the validator does and runs both stages of the promotion gate: structure, self-match, spread, margin, wins against a champion, Spearman rank agreement and the 10 minute budget. The thresholds come from the live rejection messages, not from the private node source, so treat a local pass as strong evidence, not proof. Details in `research/scoring-examples.md`.

## Build

```bash
cd tools/gate/tsc && ../../../toolchain/run go build -o /cache/bin/tsc .
```

## The default scorer

Intents without a champion are judged against the default scorer, `telegraph-wasm-baseline`. Build it with its real MiniLM weights from the local clone:

```bash
cd raw/github/telegraphprotocol__telegraph-wasm-baseline
../../../toolchain/run bash -c 'CARGO_TARGET_DIR=/cache/target-baseline \
  cargo build --release --target wasm32-unknown-unknown --features real_weights \
  && mkdir -p /cache/wasm && cp /cache/target-baseline/wasm32-unknown-unknown/release/*.wasm /cache/wasm/baseline.wasm'
```

If the clone is missing: `git clone --depth 1 https://github.com/telegraphprotocol/telegraph-wasm-baseline raw/github/telegraphprotocol__telegraph-wasm-baseline`.

## Run the gate

```bash
toolchain/run /cache/bin/tsc gates /cache/wasm/<module>.wasm \
  --intent EVENT_OUTCOME_RESOLUTION --champion /cache/wasm/baseline.wasm
```

Fixtures are read from `bench/fixtures/<INTENT>.json` (walking up from the working directory). Without one, `tsc` falls back to 10 generic cases and says so loudly. Results on generic cases say nothing about a real intent.

## First run (2026-10-07)

Official example module against the default scorer, generic fixtures:

| Check | Example | Needed |
|---|---|---|
| Stage 1 (all structural checks) | pass | pass |
| Worst self-match | 1.0000 | 0.75 or more |
| Spread | 0.3756 | above 0.05 |
| Margin | 0.1695 | above 0.2107 (the default scorer's) |
| Wins | 6 of 10 | 7 or more |
| Spearman | 0.7248 | 0.60 or more |
| Time | 5m48s | under 10m |

Two things to remember from this run. The default scorer is not a weak bar on margin. And the whole evaluation took almost 6 of the 10 minutes, nearly all of it the 24 MB default scorer running its embeddings, so a heavy module of our own could blow the budget.
