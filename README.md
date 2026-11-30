# Telegraph evaluation material

This repo holds evaluation material for the Telegraph V2 testnet, along with the tools that check and upload it. I built it for Telegraph Hackathon Season II (2026-11-01 to 2026-12-01), Evaluator track. Everything runs in Docker. Nothing is installed on the host.

Telegraph is a marketplace for answers. An app sends a question of a known type, called an intent, such as `WEATHER_FORECAST_VERIFY_GENERAL`. Miners answer it, and a scoring adapter decides which answers are good. Evaluation material is what the network uses to train and test those adapters, and to check facts. It comes in two kinds:

- Preference pairs, for judgment intents: a question, a better answer and a worse answer.
- Truth sources, for deterministic intents: a description of a free public API that gives the right answer. The node calls it and compares miners against it.

## What is on the network

All rows below are signed by one testnet address, `0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92`. Read back from the node on 2026-11-30, there were 584 eligible rows, none rejected and none on hold. All eight intents were judgment class that day, so the pairs are what the node uses now. The truth sources were uploaded while three intents were deterministic.

| Intent | Kind | Rows | Files |
|---|---|---|---|
| TASK_EXECUTION_QUALITY_GENERAL | pairs | 60 | `evalpool/live/` |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | pairs | 60 | `evalpool/live/` |
| WEATHER_FORECAST_VERIFY_GENERAL | pairs and 3 truth sources | 86 + 3 | `evalpool/out/`, `evalpool/truth/` |
| QUESTION_ANSWERING_GENERAL | pairs | 91 | `evalpool/out/` |
| DELIVERY_WINDOW_VERIFY_GENERAL | pairs | 80 | `evalpool/out/` |
| LIQUIDITY_DEPTH_VERIFY_GENERAL | pairs and 2 truth sources | 80 + 2 | `evalpool/out/`, `evalpool/truth/` |
| CORPORATE_REGISTRY_LOOKUP_GENERAL | pairs and 2 truth sources | 60 + 2 | `evalpool/out/`, `evalpool/truth/` |
| CRYPTO_TRANSFER_VERIFY_GENERAL | pairs | 60 | `evalpool/out/` |

I read every pair by hand before upload. For the 120 task and contract pairs I used a small local review app, which shows the question first and then the two answers blind, so I pick one before seeing the label. The other 457 I read directly against their sources. `evalpool/REVIEW_PROCEDURE.md` describes the app, the checklist and the checks that back the reading up. One limit, stated there too: the app did not save a per-row record of that first pass (a save bug, since fixed), so `evalpool/live/review/verdicts.json` is empty and the review rests on my word plus the scripted checks.

Do the pairs actually teach an adapter anything? I trained Telegraph's own adapter kit, unmodified, on part of the pairs and tested it on the rest. On the five judgment topics, it picked the better answer 60% of the time untrained and 75% after training, on pairs it never saw. `evalpool/improve/RESULTS.md` has the method, the per-topic numbers and the limits.

## Tutorial: add your own material

This walks through the same steps I used, from a fresh clone to rows that are eligible on the node. You need Docker and about 15 minutes. Run every command from the repo root. The first `toolchain/run` builds the toolchain image, and the first `toolchain/newkey` or `evalpool/upload` pulls the Foundry image (about 870 MB). Both happen once and take a few minutes.

### 1. Make a testnet key

```bash
toolchain/newkey
```

This runs Foundry in Docker, makes a new wallet and saves it to `.env`, which git ignores, with mode 600. It prints the address and never the private key. Use this key for testnet only. Uploading costs nothing, so the wallet needs no funds.

### 2a. Preference pairs (judgment intents)

Write one JSON object per line to `evalpool/live/<INTENT>.jsonl`, where the file name is the intent ID. Use `evalpool/live/` for every topic, including the ones where my own pairs sit in `evalpool/out/`. The files in `out/` are generated from `bench/` by `evalpool/convert.py` and are not meant to be edited by hand.

```json
{"prompt": "...", "chosen": "...", "rejected": "...", "label_kind": "preference_pair", "provenance": {"source_kind": "synthetic-human-reviewed", "source_url": null}}
```

Then check the file:

```bash
toolchain/run python3 -I evalpool/live/check.py evalpool/live/<INTENT>.jsonl
```

The checker applies the node's length limits and catches near-duplicate prompts. It also tries to pick the better answer from surface features alone (length, hedging words, word counts). If a simple model can do that more than 65% of the time, the set fails, because an adapter would learn the shortcut and not the judgment. That check caught more problems in my sets than anything else. It is noisy on small files: with a dozen pairs, a fail can be chance, so judge it on 40 pairs or more.

Then read every row yourself:

```bash
evalpool/live/review/run          # opens on http://localhost:8765
```

### 2b. Truth sources (deterministic intents)

A truth source is a JSON file in Telegraph's miner format that points at a public API. Copy one of mine and change it. `evalpool/truth/sources/CORPORATE_REGISTRY_LOOKUP_GENERAL/truth-gleif-lei-by-id.json` is the shortest. These parts matter most:

- `auth` must be `{"type": "none"}`, and the host must be public https.
- `input_schema` patterns are enforced at request time. If a required value is missing or does not match, the node does not send the request, so a pattern also guards against bad input. The LEI source uses `^[A-Z0-9]{18}[0-9]{2}$`, so a company name can never reach it.
- `intent_mapping` says which question field fills each parameter, and the JSON path in the API response where each answer field sits. The node converts units in code, so a source can report Fahrenheit (see the airport station source).

Add two or three sample questions with known answers to `SAMPLES` in `evalpool/truth/check.py`, then run:

```bash
toolchain/run python3 -I evalpool/truth/check.py <INTENT>
```

It checks the node's refusal rules, calls the real API once per sample and reads every mapped path. An intent with no samples fails with a message telling you to add them. If it passes, it writes `evalpool/truth/out/<INTENT>.truth.jsonl`, which is ready to upload.

### 3. Upload

```bash
evalpool/upload <file.jsonl>          # dry run: checks, signs, verifies, sends nothing
evalpool/upload <file.jsonl> --send   # uploads
```

The key is read inside the Foundry container and never in your shell. The node's reply is saved under `raw/api/`.

### 4. Check the state

```bash
curl -s "https://devnode.telegraphprotocol.com/api/evalpool/submissions/mine?submitter=<ADDRESS>&intent_id=<INTENT>"
curl -s "https://devnode.telegraphprotocol.com/api/evalpool/status?intent_id=<INTENT>"
```

Rows go from `quarantine` to `admitted` to `eligible`. Things that confused me:

- `rate_limited` is not about speed. One contributor can hold only part of a pool, about half of it. Rows over that share wait in quarantine.
- A pool waits for 5 contributors. Rows can be eligible and still unused until 5 different addresses have material in that pool. The status reply shows how far a pool is: `eligible_submitters` is the count that has to reach 5.
- The same truth source uploaded twice comes back `duplicate`. That is harmless.
- Check the intent's kind first. `/engine/v1/intents/<INTENT>` shows whether it is judgment or deterministic. Kinds change. Three of my topics went deterministic on 2026-11-03, and by 2026-11-30 all eight were judgment again, so both my pairs and my truth sources have been the wanted kind at some point.

## Layout

```
NOW.md        current state and dated changes, read first
VOICE.md      writing rules for this repo
evalpool/     the material, checkers, upload script, review app, improvement test
bench/        the case sets the first pairs were built from
research/     what I know about the network, one file per topic
notes/        decisions, posted texts, the kit bug report
toolchain/    Docker images and run wrappers
scoring/      the old V1 scoring modules, retired at the V2 reset and kept for their logic
tools/        local copies of the gate and adapter kit used for testing
raw/api/      saved node and API responses
```

The research files cite saved copies of Telegraph's site, docs and posts under `raw/`. Those copies are third-party pages, so they stay out of the public repo. The original URLs are in the research files.

## Research index

| File | What it covers |
|---|---|
| `research/hackathon.md`, `research/h2-rules.md` | Season II rules, timeline, prizes, judging |
| `research/update-2026-11-04.md` | the 2026-11-04 rule and intent-kind changes |
| `research/reset-2026-10.md` | the V2 reset: Sepolia, renamed intents, adapters, the pool |
| `research/protocol.md` | how the network works end to end |
| `research/testnet.md` | the public API and chain info |
| `research/evaluator-spec.md` | building and registering a scoring module |
| `research/intents.md` | the intents and a ranked shortlist |
| `research/competitors.md`, `research/community.md` | who is active, people and links |
| `research/season1.md`, `research/season1-external.md` | Season I |
| `research/*-traffic.md` | live miner answers studied per intent |

## Upstream

Kit bugs I hit while following the adapter README are reported in `telegraphprotocol/telegraph-wasm-baseline` issue #8 (text in `notes/kit-bug-report.md`).

## Licence

MIT (`LICENSE`), for my code, data and docs here. Copies of third-party code under `tools/` and `scoring/_reference/` keep their own licences. Each truth source's data keeps its provider's terms (GLEIF data is CC0).
