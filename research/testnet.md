# Telegraph testnet: what the live API exposes

All numbers here come from read-only GET requests run on 2026-10-07 against `https://devnode.telegraphprotocol.com` (the node), `https://explorer.telegraphprotocol.com/api/*` and `https://integrate.telegraphprotocol.com/api/*` (Next.js proxies in front of the same node). Saved responses are in `raw/api/` with a `_2026-10-07` suffix. `raw/api/fetch.sh` repeats every pull with curl.

Where a claim comes from the docs or a GitHub repo rather than a live call, it says so.

## How the endpoints were found

1. Guessing common paths (`/openapi.json`, `/docs`, `/swagger`, `/health`, `/engine/v1/stats`, `/rankings`, `/benchmark`, `/questions`). All 404 on 2026-10-07. The node has no OpenAPI or Swagger route of its own.
2. Grepping the JS bundles of `integrate.telegraphprotocol.com` and `explorer.telegraphprotocol.com`. The integrate bundle calls only `/api/leaderboard/miners` plus auth routes. The explorer bundle calls 17 `/api/*` routes, which led to the leaderboard, scores, epochs and full WASM registry.
3. The OpenAPI files in the public repo `telegraphprotocol/telegraph-api-docs` (`openapi/engine.yaml`, `daemon.yaml`, `miner-dispatcher.yaml`, `internal-bridge.yaml`, `bittensor-legacy.yaml`). Their `servers` entry is an older raw IP, `http://13.237.89.59:7044`. Every GET path in them was tried against devnode. The specs do not list `/leaderboard/*` or `/engine/validator/v1/*`; those came from the bundles and the docs.

## Endpoint catalogue

Status codes and sizes are from 2026-10-07. "Proxy" means the explorer or integrate site forwards to the node; the node path is given when it answers directly.

### Engine (`/engine`)

| Path | Status | What it returns | Raw file |
|---|---|---|---|
| `GET /engine/v1/intents` | 200 | `{"canonical_on_chain":134,"count":134,"with_miners":134,"intents":[{intent_id, intent_name, miner_count, description, canonical}]}` | `engine_intents_2026-10-07.json` |
| `GET /engine/v1/intents/{ID}` | 200 | `intent_id, miner_count, miners[], wasm[], wasm_count`. The `wasm` list is the same 9 empty stubs (ids 1 to 6, 8, 11, 13, blank status) for CHAT_COMPLETION and FX_NOW. Not useful. | `engine_intent_CHAT_COMPLETION_2026-10-07.json` |
| `GET /engine/v1/intents/{ID}/miners` | 200 | `{count, intent_id, miners[{id, name, slug, description, base_url, capabilities, cost_per_call, protocol}]}`. CRYPTO_PRICE gave 47. | `engine_intent_CRYPTO_PRICE_miners_2026-10-07.json` |
| `GET /engine/v1/intents/{ID}/wasm` | 200 | **Does not filter by intent.** CHAT_COMPLETION and WEATHER_CHECK both returned the same 5 registrations (ids 5, 6, 8, 11, 13, which belong to CHAT_COMPLETION, SPORTS_SCORE and WEATHER_CHECK). `limit` and `offset` are ignored. The docs page "Build a Scoring Module" says this lists every module for the intent; measured behaviour says otherwise. Use the explorer registry below. | `engine_intent_CHAT_COMPLETION_wasm_2026-10-07.json`, `engine_intent_WEATHER_CHECK_wasm_2026-10-07.json` |
| `GET /engine/v1/miners` | 200 | `{count:1896, miners[...]}`, 649 KB | `engine_miners_2026-10-07.json` |
| `GET /engine/v1/subnets` | 200 | Same payload as `/engine/v1/miners`, different order | (not saved) |
| `GET /engine/v1/job/{id}` | 200 | ERC-8183 job. Job 1: budget 1000000, miner_payment 980000, protocol_fee 20000, state "Cancelled" | `engine_job_1_2026-10-07.json` |
| `GET /engine/v1/job/{id}/result` | timeout | No response within 30 s | |
| `GET /engine/v1/signal/{hash}` | 200 | One delivered signal: request text, miner slug, intent, raw miner response | `engine_signal_example_2026-10-07.json` |
| `GET /engine/v1/ask` | 402 | x402 payment terms: `$0.01`, `eip155:84532`, payTo the Diamond; also a Solana option and an "escrow" scheme | `engine_ask_402_2026-10-07.json` |
| `GET /engine/validator/v1/wasm/{id}` | 200/404 | One registration, PascalCase fields: `RegistrationID, AuthorAddress, WasmURL, WasmHash, ActivationStatus, IntentID, RejectionReason, EvalScore, EvalDetails (JSON string), EvalErrorCount, RegisteredAt, UpdatedAt`. Ids 1 to 4 return 404 `{"error":"wasm registration not found"}`. Ids 5 to 400 all returned 200 when walked one by one. | `engine_validator_wasm_5_2026-10-07.json`, `engine_validator_wasm_80_2026-10-07.json` |
| `GET /engine/validator/v1/addresses/{addr}/wasm` | 200 | Every registration by one author. `0x8b22...5287` has 1427. | `engine_validator_address_0xffe8_wasm_2026-10-07.json` |
| `/engine/ws` | | WebSocket, documented in `engine.yaml`, not opened | |

### Scoring and leaderboard (node root)

| Path | Status | What it returns | Raw file |
|---|---|---|---|
| `GET /leaderboard/miners` | 200 | `{"epoch":391,"intents":{INTENT:[{miner_slug, score, rank, activation_status}]}}`. 122 intents in epoch 391. | `leaderboard_miners_2026-10-07.json` |
| `GET /leaderboard/miners/epoch/{n}` | 200 | Same for a past epoch | `leaderboard_miners_epoch_390_2026-10-07.json` |
| `GET /scores?intent=&miner=&epoch=&limit=&offset=` | 200 | `{"scores":[{id, epoch_id, intent_id, miner_slug, rank, score, failure_reason, scored_at}]}`, limit max 500 | `scores_CRYPTO_PRICE_2026-10-07.json`, `scores_latest_2026-10-07.json` |
| `GET /api/miners` | 200 | Full miner catalogue, 1896 entries, 2.8 MB: endpoints, input/output schemas, `supported_intents`, `wallet_address`, `total_requests_served`, per-intent `scores`, `limitations` | `api_miners_2026-10-07.json.gz` |
| `GET /api/miners/{registration_id}` | 200/400 | One miner registration including its rejection reason. Non-numeric id gives 400. | `node_api_miner_84_2026-10-07.json` |
| `GET /groundtruths/{intent_id}` | 404 | Listed in `internal-bridge.yaml` as "ground-truth question + reference answer for an intent". On devnode it is the router's plain-text `404 page not found` for every intent tried, so the route is not mounted. Also 404 under `/engine/`, `/api/`, `/engine/v1/`. | |

### Daemon (`/daemon`)

| Path | Status | What it returns | Raw file |
|---|---|---|---|
| `GET /daemon/health` | 200 | `{"status":"ok"}` | `daemon_health_2026-10-07.json` |
| `GET /daemon/api/questions` | 200 | Paginated question feed. `total: 136926`. Each row: question text, category, interest scores, routing (intent, miner, reasoning), execution result (raw miner JSON), cost, duration. Filters: `category, categories, source, sort, order, since, until, since_hours, min_interest, min_affected, min_audience, limit (max 100), offset`. No intent filter. | `daemon_questions_2026-10-07.json` |
| `GET /daemon/api/questions/top` | 200 | Top questions by interest | `daemon_questions_top_2026-10-07.json` |
| `GET /daemon/api/categories` | 200 | 15 categories with counts. PHARMA 10,387 questions, TECHNOLOGY 4,629, AI 575. | `daemon_categories_2026-10-07.json` |

### Miner dispatcher (`/miner-dispatcher`)

| Path | Status | Notes |
|---|---|---|
| `GET /miner-dispatcher/healthz` | 200 | `{"status":"ok"}` |
| `GET /miner-dispatcher/integrations` | 200 | Same list as `/api/miners`, 2.8 MB |
| `GET /miner-dispatcher/integrations/yamls` | 200 | Every miner YAML keyed by id, 3.9 MB |
| `GET /miner-dispatcher/openapi.json` and `.yaml` | 200 | Generated spec for every miner proxy route, 12 MB. Saved gzipped as `dispatcher_openapi_2026-10-07.json.gz`. |

### Node and chain bridge (node root)

| Path | Status | Example |
|---|---|---|
| `GET /` | 200 | Recent on-chain `SubnetResponse` events (block number, response strings, startchain "Base-Sepolia") |
| `GET /status` | 200 | `{"publicKey":"0xB82E4DE09f1C43BBD9ca4907c01f1EEd65a521B9",...}` |
| `GET /network` | 200 | `chainid 84532, name Base-Sepolia, contractaddress 0x5a2324aA18613FAD4e44bDF0d6c73Ec1f6D87ff8, evmhttpurl https://sepolia.base.org, evmwssurl wss://sepolia.base.org` |
| `GET /signer` | 200 | `true` |
| `GET /fees` | 200 | `1000000000000000000` (unit not documented) |
| `GET /api/validators`, `/api/validator/{addr}` | 200 | One validator, `telegraph-node-1`, `domain http://127.0.0.1`, 3 transactions signed |
| `GET /api/totalValidators` | 200 | `{"totalValidators":1}` |
| `GET /api/network/stats`, `/stats/lifetime`, `/stats/today` | 200 | `activeNodes 1`, `totalTransactions 4`, `totalMsgMinted "0"` |
| `GET /api/transactions/recent`, `/dailyTransactionCount`, `/countHistory` | 200 | Bridge transactions, 0 today |
| `GET /api/search/{hash}`, `/api/address/{addr}/overview` | 200 | Lookup helpers |
| `GET /internal/epoch/current` | 401 | Needs an internal secret |

### Explorer-only routes (`https://explorer.telegraphprotocol.com/api/...`)

These answer on the explorer but 404 on the node under the same path, so the explorer server computes or proxies them from somewhere we cannot see.

| Path | What it returns | Raw file |
|---|---|---|
| `GET /api/wasm?intent=&status=&limit=` | **The full WASM registry, grouped by intent, with the champion marked.** `{"count":3205,"intents":{INTENT:{"champion":{...}, "entries":[{rank, registration_id, author_address, intent_id, wasm_url, wasm_hash, activation_status, is_champion, eval_score, eval:{candidate_margin, champion_margin, candidate_wins, champion_wins, comparable_cases, worst_self_match, score_stddev, spearman, historical_rows_evaluated}, rejection_reason, registered_at, updated_at}]}}}`. Default limit returned 2420; `limit=5000` returned all 3205. | `explorer_wasm_all_2026-10-07.json`, `explorer_wasm_active_2026-10-07.json` |
| `GET /api/wasm/{id}` | One registration, snake_case | |
| `GET /api/epoch` | `current_epoch 391, epoch_duration "9h0m0s", next_epoch_at 2026-10-07T12:43:35Z` | `explorer_epoch_2026-10-07.json` |
| `GET /api/epochs?limit=` | 391 epochs. Epoch 1 first scored 2026-07-31T07:29Z with 17 intents. Epoch 391 scored 1,949 rows over 122 intents and 1,713 miners. | `explorer_epochs_2026-10-07.json` |
| `GET /api/canonical-intents` | 134 intents with descriptions (same set as the engine list) | `explorer_canonical_intents_2026-10-07.json` |
| `GET /api/total-validators` | `{"totalValidators":1}` | `explorer_total_validators_2026-10-07.json` |
| Proxies to node routes | `/api/leaderboard/miners`, `/api/leaderboard/miners/epoch/{n}`, `/api/scores`, `/api/integrations`, `/api/validators`, `/api/miners/{id}`, `/api/daemon/api/*`, `/api/engine/engine/v1/signal/{hash}`, `/api/wallet/country` | |

The integrate site exposes `GET /api/leaderboard/miners?limit=N` the same way (`integrate_leaderboard_miners_5_2026-10-07.json`).

**Count.** 43 distinct GET routes answered with data on 2026-10-07: 38 on the node (11 engine, 18 node root, 4 daemon, 5 dispatcher) plus 5 that only the explorer serves (`/api/wasm`, `/api/wasm/{id}`, `/api/epoch`, `/api/epochs`, `/api/canonical-intents`). That count leaves out pure proxies, the 402 on `/engine/v1/ask`, and routes that timed out or need auth.

## Chain and network facts

| Item | Value | Source |
|---|---|---|
| Chain | Base Sepolia, chain id 84532 | `GET /network` 2026-10-07; docs `protocol/addresses-and-params` |
| RPC the node uses | `https://sepolia.base.org`, `wss://sepolia.base.org` | `GET /network` 2026-10-07 |
| Diamond (Port), holds `registerWasm` | `0x5a2324aA18613FAD4e44bDF0d6c73Ec1f6D87ff8` | `GET /network`, `GET /engine/v1/ask` (payTo), docs |
| MACHINA token | `0x7b9Bd0e5f9a4D0A01db18823De1D8442C84993b7` | docs only (claimed) |
| USDC | `0x036CbD53842c5426634e7929541eC2318f3dCF7e` | docs only (claimed) |
| Treasury | `0xffe89e1f0a77C600Ad938b57180E5be3e3119f40` (also the author of registration 5) | docs; registry |
| Block explorer | `https://sepolia.basescan.org` for the chain; `https://explorer.telegraphprotocol.com` for Telegraph state | viem chain definition inside the integrate bundle; site links |
| Faucets | Base Sepolia ETH from `https://www.alchemy.com/faucets/base-sepolia`; USDC from `https://faucet.circle.com`. No MACHINA faucet found. | `raw/docs/deployment.md`, `raw/docs/troubleshooting.md` |
| Price of a paid ask | $0.01 USDC | `GET /engine/v1/ask` 402 body, 2026-10-07 |
| Validators | 1 (`telegraph-node-1`, `0xB82E...21B9`) | `GET /api/validators` 2026-10-07 |
| Epoch length | 9 h measured. The docs table says 24 h. We trust the API because it describes the running node. | `GET explorer /api/epoch` 2026-10-07 vs docs |
| Registration cost | Gas only, no bond | docs; every registry entry has `bond_amount: 0` |

The integrate bundle (`/_next/static/chunks/*.js`, 2026-10-07) contains a hard-coded Alchemy Base Sepolia RPC URL with an API key in it. We did not use it and do not copy the key here.

## Scoring numbers worth knowing

- 3,205 WASM registrations, ids 5 to 3209 with no gaps, from 54 author addresses (`explorer_wasm_all_2026-10-07.json`).
- 2,817 rejected, 262 superseded, 81 deregistered, 45 active. Active means champion: 45 of 134 intents have one.
- One address, `0x8b224783fe5b3c52b7db0cb9b1754f8812b75287`, holds 43 of the 45 champions and made 1,427 of the registrations. `0xdad201ef...a39e` holds the other two (CURRENCY_EXCHANGE, TEXT_AUTHENTICITY_CHECK).
- Registration traffic peaked 2026-08-31 with 828 registrations in one day. Since 2026-09-02 there have been 20 in total. The newest is id 3209 on 2026-10-02.
- 86 of the 134 intents have zero registrations. Three more (FX_NOW, FRAUD_RISK, KEYWORD_EXTRACTION) have one each, all rejected on 2026-10-01.
- 1,896 miners are listed as active, but they come from far fewer wallets. ONCHAIN_METRIC_VERIFY has 33 miners from 2 wallets; LIVE_SHELF_PRICE has 19 from 1 (`api_miners_2026-10-07.json.gz`, field `wallet_address`).

## Is the benchmark or ground truth visible?

No, not through any public route we found.

- The docs say Stage 2 uses "a built-in benchmark set: a fixed set of questions, each with a known-good answer and a known-bad answer" (`raw/docs/scoring/build-a-scoring-module.md`). No endpoint returns it.
- An older version of the docs (`raw/github/telegraphprotocol__telegraph-docs__history/scoring-reference.md@7017580.md`) says each epoch the scorer fetches one ground truth per intent through a `GroundTruthClient` from a `ground_truths` table. `internal-bridge.yaml` documents `GET /groundtruths/{intent_id}` for this. It is not mounted on devnode.
- `/scores`, the leaderboard and `/api/miners` give scores and failure reasons but never the reference answer.

What is visible, indirectly:

- **Fixture size per intent.** `eval.comparable_cases` in the registry. Every registration up to 2026-08-21 shows 32 cases and a default-scorer margin of 0.374 whatever the intent, so it was one generic set. From 2026-08-22 on, most show 15 cases, some fewer (FX_NOW 6, KEYWORD_EXTRACTION 12). `comparable_cases` counts cases both modules were scored on, so a number under 15 may mean some cases were skipped, not a smaller set.
- **One fixture name.** A crash message on a CHAT-style module names fixture case `capital-france` ("What is the capital of France?" is also the example in the docs). That suggests the generic set used short factual Q&A pairs.
- **Real questions and real miner answers.** `/daemon/api/questions` (136,926 rows) and `/engine/v1/signal/{hash}` show exactly what miners return: mostly raw upstream JSON, not sentences. Example, STORM_ALERT for Lisbon on 2026-10-07: the miner returned a GDACS GeoJSON blob about a cyclone in Mexico. TOKEN_HOLDER_COUNT: `{"confidence":0,"error":"upstream_unavailable",...,"verdict":"not_found"}`.
- **The default scorer's code.** Public at `telegraphprotocol/telegraph-wasm-baseline`: MiniLM-L6-v2 cosine(question, answer) 0.25, cosine(ground truth, answer) 0.50, BM25 0.15, length sigmoid 0.10. Every intent without a champion is scored by this, and its historical scores are what a new module must agree with (see `research/wasm-registrations.md`).

## Live scores look broken on many champion intents

In epoch 391 (`leaderboard_miners_2026-10-07.json`), 19 of the 45 intents with a champion gave every miner a score under 1e-6, and 3 more (AGENT_TASK, STOCK_PRICE, TASK_COMPLETION) were not scored at all. CRYPTO_PRICE scored all 47 miners at most 3.2e-28. GAS_PRICE, WALLET_BALANCE_CHECK, CVE_LOOKUP, SPORTS_SCORE, LANGUAGE_TRANSLATION, TOKEN_HOLDER_COUNT and others look the same. Intents on the default scorer show normal spreads (VULNERABILITY_TRIAGE top score 0.605, EVENT_OUTCOME_RESOLUTION 0.660). Our reading: those champions were tuned to the fixture set and collapse on the live ground truth. We cannot confirm it without seeing the live ground truth.
