# Telegraph code map

What is on GitHub, what each repo is for, and which files matter for someone building a scoring module (Evaluator track), a miner, or an app.

All repos were cloned on 2026-10-07 with `git clone --depth 1` into `raw/github/<owner>__<repo>/`. The `.git` directories were removed afterwards. To keep the tree small, `node_modules/`, `target/` and every file over 5 MB were deleted from the clones, with one exception: `telegraphprotocol__telegraph-wasm-baseline` was kept whole because its 22.5 MB MiniLM weights file is part of the official reference module. The commit each clone came from is listed below so anyone can re-fetch the same bytes.

## The one fact that shapes everything else

**The validator node is closed source.** The code that loads a scoring module, runs Stage 1 and Stage 2, and computes "rank agreement" lives in a private Go repo. The docs that were briefly public named it `github.com/telegraphprotocol/Telegraph` (branch `develop`), and `telegraph-api-docs/openapi/internal-bridge.yaml:38-39` names `github.com/AnomalyFi/Telegraph`. Both return HTTP 404 to `gh api repos/<name>` (checked 2026-10-07). The file names we know (`pkg/scoring/candidate_eval.go`, `pkg/listener/listener.wasm.validate.go`, `pkg/wasm/runtime/runtime.go`) come from a docs page that was published and then redacted on 2026-08-11. See `research/scoring-examples.md` for what that page said and how the community rebuilt the gate.

## Official repos (github.com/telegraphprotocol)

Listed with `gh repo list telegraphprotocol --limit 100` on 2026-10-07. 21 repos, none archived, none forks.

### Directly relevant to the Evaluator track

| Repo | Commit | Lang | What it is |
|---|---|---|---|
| telegraph-wasm-baseline | dfa0cf7 (2026-08-20) | Rust | The production default scorer. This is the "built-in default scorer" a new module is benchmarked against when an intent has no active champion. |
| telegraph-examples | facdb95 (2026-08-12) | TS, Rust, Go | End-to-end protocol examples. Contains `wasm-scoring-module/`, the minimal Rust module and the official `go-tester`. |
| telegraph-docs | efd953f (2026-09-16) | Markdown, Next.js | The docs site. `scoring/build-a-scoring-module.md` is the public spec for scoring modules. |
| telegraph-api-docs | 4d9f971 (2026-07-03) | OpenAPI YAML | API reference. `openapi/internal-bridge.yaml` documents `/scores` (line 1633), `/groundtruths/{intent_id}` and the scoring tables. |
| tg-miner-integration | 982444d (2026-10-02) | TS, Next.js | The "integrate" app (integrate.telegraphprotocol.com). Registers miners and WASM modules. `src/wasmAbi.ts` holds the `registerWasm`, `getWasm` and `WasmRegistered` ABI. `app/wasm/` is the WASM registration page. |
| telegraph-hackathon-submissions | d549059 (2026-09-21) | TS, Python | The Season I submission site. Tracks are `miner`, `wasm`, `track3` (`backend/src/models/submission.ts:4`). |

Key files in these repos:

- `telegraphprotocol__telegraph-wasm-baseline/src/lib.rs`. Exports `rank_answer`, `rank_answer_cached`, `breakdown_answer`, `embed`, `cosine_sim`, `bm25_score`, `alloc`, `dealloc`. The composite is at lines 54-57 and 126-132: `0.25*cos(question, answer) + 0.50*cos(ground_truth, answer) + 0.15*bm25(ground_truth, answer) + 0.10*sigmoid((len_bytes - 50)/20)`, clamped to [0,1]. Blank answer returns 0 at line 155.
- `.../telegraph-wasm-baseline/src/embed.rs`. MiniLM-L6-v2 forward pass. Default build uses a hashed "projection" embedding that is not semantic; `--features real_weights` uses `weights/minilm_l6_v2_q8.bin` (INT8). Max sequence 128 tokens (`src/tokenizer.rs:37`), so anything past roughly 100 words is ignored by the embedding.
- `.../telegraph-wasm-baseline/src/bm25.rs`. Single-document BM25, k1=1.5, b=0.75 (lines 21-22), IDF treated as constant.
- `.../telegraph-wasm-baseline/src/math.rs:15`. Cosine, with negative values clamped to 0.
- `telegraphprotocol__telegraph-examples/wasm-scoring-module/go-tester/main.go`. The official tester. 74 lines. Loads the module in wazero with no host imports, writes the three strings via the module's own `alloc`, calls `rank_answer`, prints the f32. Empty string is passed as `ptr=0, len=0` without calling `alloc` (lines 45-48).
- `telegraphprotocol__telegraph-examples/wasm-scoring-module/rust-module/src/lib.rs`. Minimal word-overlap module with a 1 MB static bump allocator (lines 9-27). Returns 1.0 on exact match, else the fraction of answer words found in the ground truth.
- `telegraphprotocol__telegraph-docs/scoring/build-a-scoring-module.md`. Interface (lines 69-121), Stage 1 and Stage 2 description (lines 354-438), registration with `registerWasm(bytes32 wasmHash, string wasmUrl, string intent, address feeAddress)` (line 458), keccak256 hashing (lines 477-492), status endpoints (lines 655-701).
- `telegraphprotocol__telegraph-docs__history/scoring-reference.md@7017580.md`. Not a clone. This is the deleted pre-redaction page, fetched on 2026-10-07 with `gh api repos/telegraphprotocol/telegraph-docs/contents/scoring/scoring-reference.md?ref=7017580`. History of that path: `7017580` published it (2026-08-11 18:33), `fe45f5c` "docs: redact ranking internals, correct the bond claims, drop private-repo links" (18:53), `4f17127` dropped the unused exports, `ae8c780` deleted it (2026-08-12).
- `telegraphprotocol__telegraph-hackathon-submissions/backend/src/lib/validatorClient.ts`. How Season I submissions were checked. WASM entries are looked up at `/api/wasm/{id}` (line 45), and had to be registered before `2026-08-31T23:59:59Z` (`backend/src/lib/deadlines.ts:13`). Miner prize scoring normalises each miner's per-intent score by the top score in that intent: `mine.score / top.score` (line 102). A WASM submission needs one github.com URL per registration id (`backend/src/routes/submitShared.ts:69-86`).

### Relevant to Miners and Apps

| Repo | Commit | Lang | What it is |
|---|---|---|---|
| telegraph-cloudflare-plugin | ccea899 (2026-09-07) | TS | Turns a Cloudflare Worker into a registered miner (`packages/sdk` middleware plus a deploy step that writes the YAML and registers). |
| telegraph-mcp | c2e5615 (2026-07-23) | TS | MCP server exposing Telegraph inference as tools with automatic x402 payment. |
| telegraph-chatbot | a310d13 (2026-07-23) | Python | Reference miner: a RAG chatbot over Telegraph docs (LiteLLM to AWS Bedrock). `knowledge/code_architecture.txt` describes node internals (Postgres `ground_truths` table at line 57). |
| telegraph-usecases | 73beda9 (2026-08-04) | TS | Six demo apps (adguard, reviewradar, scholarguard, supersignal, trustfilter, truthwire) that pay over x402. |
| telegraph-trustfilter, telegraph-reviewradar, telegraph-scholarguard | May 2026 | JS/TS | Standalone copies of three of the use cases above. |
| telegraph-polymarket-bot | ea959c5 (2026-04-29) | TS | Demo trading bot app. |
| telegraph-guide | 20e7fc4 (2026-10-02) | TS, Next.js | Interactive onboarding guide site (`src/lib/paths.ts` lists the paths). |
| tg-terminal-frontend | 6e189aa (2026-05-17) | TS, Next.js | Terminal / job UI. |

### Not relevant

| Repo | Why |
|---|---|
| tg-website-frontend (124 MB clone before trimming) | Marketing site. `src/components/landing/redesign/evaluator-competition.tsx` has the one-line pitch: "Evaluators compete over how that performance should be measured." |
| tg-website-backend | NestJS site backend. |
| telegraph-skills (183 MB on GitHub, 81 MB clone) | A copy of OpenClaw, a personal assistant project. Unrelated to scoring. Kept but trimmed. |
| telegraph-subnet | Old Bittensor subnet (Python, last commit 2025-04-22). No WASM, no gate. |
| Telegraph-Node-UI | Create React App UI from 2023. |

No repo was skipped for size. The largest, telegraph-skills, is 183 MB on GitHub (`diskUsage` from `gh repo list`), under the 200 MB limit.

## How the official pieces connect

1. A miner registers a YAML (SHA-256 hash) through `tg-miner-integration` or `telegraph-cloudflare-plugin`.
2. Every epoch the closed node asks each miner the intent's question, runs an LLM to turn the miner's raw JSON into a prose `converted_answer`, and scores `(question, ground_truth, converted_answer)` with the intent's active WASM module. Source for the conversion step: the live `/scores` rows quoted in `raw/github/Harshyadav442277__miner/track2/recon/2026-08-27-node-gate-analysis.md` section 4. We have not re-measured this ourselves.
3. A scoring author builds a module like `telegraph-wasm-baseline` or the `rust-module` example, tests it with `go-tester`, hosts it, and calls `registerWasm` with its keccak256.
4. The node fetches it, runs Stage 1 and Stage 2, and either promotes it to `active` for that intent or records a `RejectionReason`.

## Community repos

Found on 2026-10-07 with `gh search repos "telegraph protocol"`, `gh search repos "telegraph hackathon"`, `gh search repos "telegraph scoring module"`, `gh search repos "telegraph wasm"`, `gh search repos "telegraph miner"`, `gh search code "rank_answer" --language Rust`, `gh search code "telegraph-wasm-baseline"`, `gh search code "worst_self_match"`, `gh search code "candidate_eval.go"`. `gh search code "rank_answer"` and `gh search code "registerWasm"` without filters returned only unrelated projects (BLIP, Kotlin, Cosmos). Code search hit the rate limit once; the remaining queries were run after the reset.

### Scoring modules and gate tooling (cloned)

| Clone dir | Commit | What | Main files |
|---|---|---|---|
| zkasuran__telegraph-scorer-lab | 0e87033 (2026-09-25) | Source and research for the "salience" scorer that held all 45 canonical intents. Description says "Private working lab" but the repo is public. | `module/`, `c-scorer/`, `harness/`, `docs/`, `research/`, `worklogs/` |
| zkasuran__telegraph-salience-scorer | eff7c7c (2026-10-02) | The registered champion binaries (wasm only) plus `PROVENANCE.json` and `NOTICE` listing which upstream modules some builds were forked from. Binaries over 1 MB deleted. | `README.md`, `NOTICE`, `PROVENANCE.json`, `rev/*.py` |
| RaYYeR220__touchstone | 2d02900 (2026-08-30) | Fact-extracting scorer (46 per-intent builds) plus `tsc`, a Go/wazero tool that emulates both gates and runs 16 attacks. | `crates/touchstone-core/`, `tools/tsc/internal/gates/gates.go`, `docs/the-gate.md` |
| Harshyadav442277__miner | c90e4b9 (2026-10-01) | Season I tracks 1 and 2. `track2/recon/` has the best written reconstruction of the gate. Was 2.2 GB, trimmed to 51 MB. | `track2/recon/2026-08-27-node-gate-analysis.md`, `track2/scorer/`, `track2/harness/` |
| Harshyadav442277__telegraph-factscore | a4a9bf9 (2026-08-31) | Typed fact scorer, CRYPTO_PRICE and others. | `src/lib.rs`, `PROOF.md` |
| shreshth006__telegraph-factscore | 71ef323 (2026-08-31) | Sibling of the above with a hybrid MiniLM variant. 312 MB `dist/` deleted. | `src/lib.rs`, `hybrid/lib.rs`, `harness/` |
| IamHarrie-Labs__telegraph-typed-scorer | 9136d87 (2026-09-22) | Baseline fork with a numeric fast path. | `telegraph-typed-scorer/src/lib.rs`, `bench.py` |
| vishal10menon__vernier | a79b766 (2026-09-07) | Quantity-aware scorer, 16 KB wasm. | `src/`, `RESULTS.md` |
| sneg55__verdictlock | 9f06db3 (2026-08-24) | URL_SCAN scorer with verdict and target binding. | `module/src/lib.rs`, `harness/` |
| ssoni4751__telegraph-wasm-scoring | 038102b (2026-08-31) | Baseline fork with numeric contradiction penalty (CHAT_COMPLETION). | `src/lib.rs`, `src/bm25.rs` |
| Bsh54__telegraph-scorers | d10bb39 (2026-09-25) | One scorer per intent, baseline-derived. | `source/src/lib.rs`, `source/src/numeric.rs` |
| mrnetwork0001__Truvian | 2266cdf (2026-09-30) | Miner plus ONCHAIN_TX_LOOKUP scorer (held champion twice). | `scorer/src/lib.rs` |
| PugarHuda__amanat | 08426e4 (2026-09-07) | Weather miner, scorer and ERC-8183 app. | `scorer/src/lib.rs`, `scorer/harness.mjs` |
| Sireadell__onchain-tx | 8d91a69 (2026-09-27) | ONCHAIN_TX_LOOKUP miner and scorer. | `scoring-module/src/lib.rs` |
| Datwebguy__onlookout | a1bb6bb (2026-08-31) | WEATHER_FORECAST miner and scorer. | `scorer/src/lib.rs` |
| jadonamite__Brier | d5e1163 (2026-08-31) | Scorer plus a Rust (wasmi) Stage 2 harness. | `brier/src/lib.rs`, `bench/` |
| vip-ultr__optivis-telegraph-miners | 0ba9e61 (2026-08-31) | Financial miners and eight CRYPTO_PRICE scorer versions. | `scorers/*/src/lib.rs` |
| pawansatoshi__Veridex | 413c2be (2026-09-06) | Miner with C scorer experiments. | `telegraph/evaluation/*.c` |
| Ruddxxy__tg-spike | db516b4 (2026-08-21) | Relative-error scorer plus a wasmtime host runner and gate emulator. | `crates/eval-script/`, `crates/corpus-eval/examples/promotion_gates.rs` |
| neromtoobad__telegraph-wasm-check | 1685e53 (2026-08-31) | Go/wazero pre-registration checker. | `main.go`, `checks.go`, `compare.go`, `fuzz.go` |
| drained69__DegenLens | f40c205 (2026-09-08) | Miner and app. `miner/scorer/src/lib.rs` is an MIT-licensed copy of the salience scorer source from before its licence change, plus champion-wrapping build scripts. | `miner/scorer/` |
| GreatSage-dev__Assay | 55ad40a (2026-08-31) | FACT_CHECK scorer, forked into some salience builds. | `src/` |
| udirobert__elcaro | 7d90dbc (2026-10-05) | Contains `eval/scorer/src/lib.rs` with `rank_answer`. | `eval/scorer/` |
| egbujor-emmanuel__telegraph-url-scan-scorer | 74f35c1 (2026-08-28) | Binaries only (URL_SCAN and others), no source. | `README.md` |
| xyzbutworse__interlock-telegraph-wasm | 82ccea8 (2026-09-01) | Binaries only, ONCHAIN_TX_LOOKUP. | `README.md` |
| fore-site__kore | 6acd70b (2026-08-19) | Exports `evaluate()` via wasm-pack. Wrong interface for the node. | `src/scoring.rs` |
| MachineLearning-Nerd__textguard-eval | 9824344 (2026-07-02) | README and plan only. | `README.md` |
| devIykee__addressguard, uyscuttyy__telegraph-trust-risk-miner | Aug-Sep 2026 | Miners that mention the gate fields in docs. | `README.md` |
| Harshyadav442277__Telegraph, shreshth006__Preflight | Aug 2026 | Miner work with `docs/SCORING-LOG.md` notes on live scores. | `docs/` |
| zkasuran__telegraph-empanel | 846c39e (2026-09-05) | Track 3 app (jury of miners). | `README.md` |
| 0xWick__telegraph-examples | 6bbdc87 (2026-07-14) | Older copy of the official examples by a Telegraph docs author. Missing `wasm-scoring-module/`. Use the official one. | |
| 0xWick__Telegraph-api-docs | 4d9f971 | Byte-identical to `telegraphprotocol/telegraph-api-docs` (`diff -rq` printed nothing). | |

The clone directory names map to GitHub URLs as `owner__repo` to `github.com/owner/repo`.

Per-module algorithms, gate results and judgments are in `research/scoring-examples.md`. People and Season I results are in `research/competitors.md`.
