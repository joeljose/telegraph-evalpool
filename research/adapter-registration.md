# Registering an Evaluator adapter on the testnet

What it takes to go from our trained adapter to an Active registration, checked on 2026-11-01 between 11:40 and 12:30 UTC. Nothing was registered, signed, sent or uploaded.

Sources, and how they were read:

- Docs: Anjoman serves the docs at https://anjoman.ai/docs as HTML only; every `.md` route and `llms.txt` returned 404 on 2026-11-01. The pages come from the public repo `telegraphprotocol/telegraph-docs` at commit `f029ccf` (2026-11-01 07:03 UTC), and that is what is saved under `raw/docs-2026-11-01/` (each file has a header with the commit and the live URL). The pages cited most are `scoring/build-a-scoring-module.md`, `scoring/train-a-scoring-adapter.md`, `scoring/upgrade-shared-foundation.md` and `protocol/addresses-and-params.md`.
- Kit: `raw/github/telegraphprotocol__telegraph-wasm-baseline__2026-11-01` (commit `1ed063e`, still the head of `main` on 2026-11-01), mainly `README.md` and `cmd/adapterexec/main.go`.
- Live node: read-only GETs to `https://devnode.telegraphprotocol.com`, saved as `raw/api/*_2026-11-01.json`.
- Chain: read-only `cast call` and `cast receipt` against `https://ethereum-sepolia-rpc.publicnode.com`, run in the `ghcr.io/foundry-rs/foundry` image. Output in `raw/api/chain_reads_2026-11-01.txt`.
- Anjoman Evaluate page: the JavaScript bundle of https://anjoman.ai/dashboard/eval, fetched without logging in and searched for the registration form.
- Local test: we exported one of our improvement-test adapters as a delta package, ran the kit's `adapterbuild lora` check on it and ran the reference executor `adapterexec` in Docker on this laptop. Nothing left the machine. Scratch files are outside the repo.

"Docs claim" marks what a page says. "Measured" marks what we ran or read back.

## 1. The steps, from trained adapter to Active

### 1.1 Get `foundation.json` and the Foundation Model

Every validator runs one shared Foundation Model, `modernbert-base-lora16-v1`. It is a GitHub release of `telegraphprotocol/telegraph-foundation`, published 2026-10-31 18:19 UTC (measured, `gh api .../releases`). Five assets:

| File | Size | Needed for |
|---|---|---|
| `foundation.json` | 1,369 B | export and the `adapterbuild` check |
| `foundation_lora_fp32.onnx` | 599,117,769 B | the executor, and local scoring |
| `foundation_engine.wasm` | 2,686,528 B | the executor, and local scoring |
| `tokenizer.json` | 3,583,486 B | reference; the node tokenises |
| `SHA256SUMS` | 344 B | checking the four above |

Measured: we downloaded all five on 2026-11-01 and `sha256sum -c SHA256SUMS` passed. The foundation hash is `0a49b325...f8e6`, the engine `77643d6e...92de`, the tokenizer `67bc76f8...c456`, matching `protocol/addresses-and-params.md` and the kit README. The docs say to use the released files, never a local `export_foundation.py` build, because a different hash is rejected as `foundation_mismatch`.

### 1.2 Export the delta (`export_adapter`)

```
python -m float_runtime.export_adapter --run <run dir> --intent <PREFIX> --class judgment --foundation foundation/foundation.json
```

`--intent` is the family prefix we register on (for example `CRYPTO_TRANSFER_VERIFY`, not `..._GENERAL`). All three of our families are judgment class (measured, `GET /api/wasm?resolve=<intent>`). Output is one safetensors file, 6.8 MB at rank 8 (docs claim; measured 6,776,916 B).

**Measured snag.** Exporting our fold-0 adapter from the improvement test (`/cache/runs/improve/fold0`) failed:

```
ERROR: /cache/runs/improve/fold0/adapter/tokenizer.json has sha256 3703d011..., not the node's tokenizer 67bc76f8...
```

`train_adapter` saves the tokenizer with `save_pretrained`, which writes `truncation.max_length` 512 into the file. The vocabulary and added tokens are identical to the pinned file (we compared the JSON); only that field differs, so the token ids are the same. Replacing `tokenizer.json` in a copy of the adapter folder with the released one and exporting with `--adapter <copy>` worked. The kit README and docs do not mention this. Either Telegraph's own training runs save a different file, or every author hits it. Worth asking.

### 1.3 Check the package (`adapterbuild lora`)

```
go run ./cmd/adapterbuild lora --intent <PREFIX> --package <file>.safetensors --foundation foundation/foundation.json
```

It runs the node's own Stage 1 parser: foundation and tokenizer hashes, class against the intent catalogue, rank 1 to 16, target modules among `Wqkv`, `Wo`, `Wi`, the 178 tensor shapes, offsets, size up to 64 MiB, every value finite. With `--foundation-onnx` and `--engine` it also loads the package on the Foundation Model and scores one input twice (docs claim, `train-a-scoring-adapter.md` step 4). It prints the keccak256 to register.

Measured: built in the toolchain image (Go 1.26) and run on our exported package, it passed in 48 ms: `rank 8 alpha 32; 178 tensors`, keccak256 `0xf6933b12...06e9`. That package is a pooled test model, not one we would register.

The class matters. Ten registrations by `0x3035476c...` on 2026-11-01 between 05:21 and 05:28 UTC were rejected with `lora adapter: class_mismatch: class "hybrid", the intent needs "judgment"` and re-registered as judgment about 80 minutes later (measured, `raw/api/wasm_all_2026-11-01.json`, ids 28 to 36).

### 1.4 Host the `.safetensors` file

Rules (docs claim, `build-a-scoring-module.md`): a public `https://` or `ipfs://` URL, the exact bytes (a host that re-encodes breaks the keccak match, which is rejected at the first attempt), downloaded within 120 seconds, at most 64 MiB. The docs advise uploading first, downloading it back and hashing what came back.

What has worked or been tried on the live registry (measured, `raw/api/wasm_all_2026-11-01.json`):

| URL kind | Example | Outcome |
|---|---|---|
| Plain `http://` on a raw IP or `sslip.io` name | Telegraph's own ids 19 to 44, `http://adapter-exec.13.237.89.59.sslip.io/adapters/...` | downloaded and promoted (ids 25, 27, 37 to 44 are canonical) |
| `raw.githubusercontent.com` at a commit hash | id 26 (zkasuran, `0x8b224783...`) | never downloaded: it failed the remote check first |
| Cloudflare Workers | id 45, a comparator on `WEATHER_CHECK` by `0xfec66e0f...` | downloaded and promoted |

So the node accepts plain HTTP in practice, even though the docs and the Anjoman form ask for HTTPS. We would still use HTTPS.

Measured: `raw.githubusercontent.com` serves the id 26 package (6,777,572 B) with status 200 and no redirect. GitHub release assets answer with a 302 to `release-assets.githubusercontent.com`. The docs say the node does not follow redirects for the runnable URL; they do not say whether the binary download follows them. A raw GitHub URL pinned to a commit avoids the question. The file is small, public anyway (the node publishes the URL), and does not change.

**Does Anjoman host or publish it for us? No.** The Evaluate page (https://anjoman.ai/dashboard/eval, bundle read 2026-11-01) has a "Hosted file link" field: "Host your .wasm on any public file service (an https:// or ipfs:// link)". It posts that link to `/registrations/hash-remote`, which fetches and hashes the file on Anjoman's side, then shows the keccak256. There is no upload. The page does more than the docs say, though:

- It now has a "Runnable endpoint URL" field ("A hosted endpoint serving this same module ... It isn't called until the next epoch settles"). The docs page, edited the same day, still warns that the form does not ask for one. The bundle is newer than the warning.
- A wallet user approves 102% of `entityBonds()[2]` in MACHINA, then the page calls `registerWasm(hash, url, prefix, feeAddress, runnableUrl)` from the wallet. The page first checks the MACHINA balance and refuses if it is short.
- An email user (a Privy smart wallet) sees the notice "Submitting sponsored registration" and "no gas needed": the page posts `{wasmUrl, intent, feeAddress, wasmRunnableUrl}` to Anjoman's `/registrations/wasm` and Anjoman sends the transaction. The bundle does not show who posts the bond on that path.

### 1.5 The runnable endpoint (`cmd/adapterexec`)

What it is: a small Go HTTP server that loads the Foundation Model, the engine and one package with the node's own runtime, and answers `POST {"batch":[{"tokens":[...]}, ...], foundation_hash, adapter_hash, tokenizer_hash, input_root}` with `{"results":[{"score": <f32 bits as uint32>}], ...}` plus the three hashes it actually ran (kit `cmd/adapterexec/main.go`). The node tokenises, so the executor needs no tokenizer. It refuses to start if a file's sha256 differs from the pinned hash.

What it needs:

- The package, `foundation_lora_fp32.onnx`, `foundation_engine.wasm`, and four environment variables (`FOUNDATION_MODEL_PATH/HASH`, `FOUNDATION_ENGINE_WASM_PATH/HASH`).
- A TLS reverse proxy or tunnel in front. The node refuses loopback, private, link-local and `100.64.0.0/10` addresses and does not follow redirects (kit `pkg/wasm/remote/remote.go`, `README.md`). That client code accepts both `http` and `https` URLs.
- CPU only. No GPU. The engine is WebAssembly, 32-bit floats, one thread (docs claim, `train-a-scoring-adapter.md` "Determinism").
- Memory: the sources disagree. The docs say give it at least 5 GB, it uses about 4.2 GB, and it is killed while loading under a 4 GB limit. The kit README says about 1.8 GB. **Measured** in Docker with a 6 GB limit: 2.36 GiB right after loading, and still 2.37 GiB at the peak of a 30-text batch (sampled every 10 s). We did not sample the moment of loading or try a lower limit. Steady use is about 2.4 GiB; the docs' 4 GB kill is about loading. So 4 GB probably works and 5 GB is safe.

Speed. Docs claim 13 to 14 s per 512-token text on a laptop CPU, so 30 texts take about 7 minutes, against a 30-minute budget. **Measured** on this laptop (AMD Ryzen 7 7445HS, 12 threads, in Docker): the executor loaded in about 3 s; a batch of 2 texts of 512 tokens took 39.1 s; a batch of 30 took 8 min 16 s, so 16.5 s per text, well inside the 30-minute budget. The first two texts of the 30-text batch were the same as the 2-text batch and came back with identical bits (`1084194714`, `1081530540`). One core is busy (CPU at about 100%), so a 2-vCPU host scores as fast as a 12-thread laptop if its cores are as quick. Real texts are often shorter than 512 tokens and score faster.

How long it must stay up. Docs: "Keep the endpoint up until your registration leaves `pending`" and "It must stay up until your registration is decided" (`build-a-scoring-module.md`, `train-a-scoring-adapter.md`). The endpoint is called only by the remote check, before download. The validator then re-scores the same texts itself, and the hidden competition is never sent to the endpoint. So once the registration is Active, the endpoint is no longer used, and nothing in the docs or kit says it is called again. Two cases where it would be:

- A Foundation Model update. Adapters built for the old hash are `superseded` for good; a new package must be registered and checked again (`upgrade-shared-foundation.md`).
- Retries. `408`, `429` and `5xx` are retried at the next epoch rollover or within the hour, up to 3 attempts. An endpoint that is down when first called is not rejected at once.

Our reading, not confirmed: up during the check, which is roughly the first 1 to 2 hours after the transaction, then off once the status is `active`. If the family's pool is not ready (see section 3), the registration can sit in `pending` for days, and the docs' advice means keeping the endpoint up for all of that time. Whether the endpoint is called again after the remote check passed, while the round waits for material, is an open question.

The examples repo has a pre-flight script, `telegraph-examples/evaluator-adapter/check-executor.ts`, that sends an endpoint the validator's request and checks the reply. It is TypeScript (`npm run adapter:check-executor`), so it would run in a Node image.

### 1.6 The `registerWasm` call

```solidity
registerWasm(bytes32 wasmHash, string wasmUrl, string intent, address feeAddress, string wasmRunnableUrl) returns (uint256)
```

| Argument | Value for us |
|---|---|
| contract | the Diamond, `0x3624EB012B5E998BB57B6bE6C9Cfc9c4bc5eb99b`, Ethereum Sepolia (11155111) |
| `wasmHash` | keccak256 of the hosted bytes, from `adapterbuild` or `cast keccak < file` (not `sha256sum`, not Python's `sha3_256`) |
| `wasmUrl` | the hosted package |
| `intent` | the prefix: `CRYPTO_TRANSFER_VERIFY`, `WEATHER_FORECAST_VERIFY` or `CONTRACT_OBLIGATION_AUDIT`. All three are in `getPrefixes()` (measured, 134 prefixes). A non-prefix reverts `not a registered prefix`. |
| `feeAddress` | where MACHINA earnings go; non-zero or it reverts `zero fee address`. It can be a different, cold address. |
| `wasmRunnableUrl` | the executor URL; empty reverts `IntentRegistryFacet: empty runnable URL` |

Order of calls (docs claim): approve the Diamond for the bond in MACHINA, then a free `cast call` dry run of `registerWasm` (it returns the id or the revert reason; without the allowance it fails with `ERC20InsufficientAllowance`, data `0xfb8f41b2`, and hides other errors), then `cast send`. `registerWasmFor` is the same with an EIP-712 signature (domain `Telegraph`, version `1`, chain 11155111, the Diamond as `verifyingContract`) so someone else can pay the gas.

Measured: Telegraph's own registration 25 (tx `0x1ac7b6f8...e000`, 2026-10-31 17:27:36 UTC) called selector `0xc4feb8ed`, which is `registerWasm(bytes32,string,string,address,string)`. It used 2,066,761 gas at 20 wei, and its logs include a MACHINA transfer into the Diamond of 5.74 MACHINA. The registry API shows `bond_amount: 0` for that record and for all 49 others. So the bond is taken on chain even though the API field stays 0.

Our address `0xeD75...1E92` today (measured, 11:54 UTC): 0 Sepolia ETH, 0 MACHINA, allowance 0, `metaTxNonce` 0.

### 1.7 What the node does, and how long it takes

Order (kit README section 7, docs `train-a-scoring-adapter.md` step 6):

1. The node sees the transaction at Sepolia's `safe` block, about 10 to 15 minutes after it is mined. Measured for id 25: tx at 17:27:36, `registered_at` 17:37:42, ten minutes.
2. It waits for the first epoch confirmed after the registration (`awaiting_seed_epoch`). Testnet epochs are now 1 hour (measured, explorer `/api/epoch`: `epoch_duration 1h0m0s`, epoch 1962 at 11:50 UTC; they were 5 minutes on 2026-10-29).
3. It also waits until the intent has public evaluation material, at least 10 usable pairs.
4. Remote check: one batch of 15 public pairs (up to 30 texts) to the runnable URL. The identity echo must match, and at least 70% of pairs must be in the right order. 30-minute budget.
5. Download, keccak check, Stage 1 against the validator's own foundation.
6. Confirmation: the validator scores the same texts itself; every score must equal the endpoint's bits, or `remote score mismatch`.
7. Competition on 30 hidden pairs, seeded by a later epoch. With no module on the family, 70% makes it `first_canonical`. With one, it needs the incumbent's rate on the same sample plus 2 points, and 70%. For a family, 60% on each child with 10 or more pairs. Each of our families has one child, `_GENERAL`. Fewer than 5 contributors, or fewer than 10 usable pairs in the sample, and the candidate waits in `pending` with no time limit and no attempt used.

Docs claim: plan for up to about 1.5 hours from transaction to Active, most of it the epoch wait. Measured on the registry, `registered_at` to the last update (add about 10 minutes for the transaction to be seen):

| Id | Family | Outcome | Minutes |
|---|---|---|---|
| 25 | CUSTOMER_TICKET_RESOLUTION | canonical, 89.29% on 28 | 30 |
| 27 | CODE_REVIEW | canonical, 91.30% on 23 | 73 |
| 38 | EMAIL_SECURITY | canonical, 93.33% on 30 | 46 |
| 43 | VENDOR_VERIFY | canonical, 96.67% on 30 | 81 |
| 31 | SANCTIONS_SCREENING_MATCH | rejected at remote check, 9 of 15 (60.0%) | 65 |
| 26 | THREAT_INTELLIGENCE | rejected at remote check, 8 of 15 (53.3%) | 82 |

A rejection is final for that registration. A new attempt is a new package (new hash), a new transaction and a new bond.

## 2. The bond

| | Value | Source |
|---|---|---|
| Amount in USD | $5.00 (`5000000`, 6 decimals) | measured, `entityBonds()` 2026-11-01 11:54 UTC |
| Amount in MACHINA | 5.136 MACHINA (`5136304868185186179` wei) | same call; it moves with the pool price (6.35 on 2026-10-29, 5.29 in the docs, 5.74 paid on 2026-10-31) |
| What the Anjoman page approves | 102% of that, about 5.24 MACHINA | bundle |
| Docs' suggestion | approve 20 MACHINA, only the bond is taken | `build-a-scoring-module.md` |

### Getting the tokens (docs claim, `protocol/addresses-and-params.md`)

1. **Sepolia ETH** from any public faucet. The docs name none and say most need a sign-in, a captcha or some mainnet ETH. Pages that answered with status 200 on 2026-11-01: Google Cloud's Web3 faucet (needs a Google account), the pk910 proof-of-work faucet `sepolia-faucet.pk910.de` (no account, you mine in the browser), Alchemy, Chainlink and Infura (accounts; Alchemy and Chainlink have asked for a mainnet balance in the past, not checked today). Neither Telegraph nor Anjoman runs one; the only no-gas path is the Anjoman email-account flow above. Gas is cheap: Sepolia was at 17 wei on 2026-11-01 (measured, `cast gas-price`), so the 2.07 M gas registration above cost about 0.00000000004 ETH. The docs' 0.01 ETH is far more than enough.
2. **Test USDC**: anyone can call `mint(address,uint256)` on `0xcc194e1a843B658526D0D5C431f670028582Ae17`. 10 USDC is `10000000`.
3. **MACHINA**: swap USDC on the MACHINA/USDC pool (`0x3AF68f69...B0f7`, 0.3% tier) through Uniswap SwapRouter02 `0x3bFA4769FB09eefC5a80d6E87c3B9C650f7Ae48E` with `exactInputSingle`. The docs say 6 USDC buys about the 5.3 MACHINA bond; at today's 5.14 that still holds. Swap 7 to 8 USDC for margin.
4. Approve the Diamond for the MACHINA, then register.

That is six transactions from our address (mint, approve router, swap, approve Diamond, dry run is free, register), all paid in Sepolia ETH. Nothing costs real money.

### Refund

Docs claim: the bond is returned in full when you deregister (`deregisterEntity(registrationId, 2)`), never slashed, and withdrawn after a 2-day delay with `withdrawMinerBond()`; `releasedMinerBond(address)` shows the amount and unlock time (`build-a-scoring-module.md` "What it costs", `addresses-and-params.md`).

On rejection the docs say nothing about an automatic refund. They say deregistering a module that is not live (pending, rejected or replaced) "just marks it inactive", so a rejected registration can be deregistered to release its bond. We read that as: rejection keeps the bond locked until we deregister, then 2 more days. Telegraph's own test addresses deregistered most of their failed registrations (ids 3 to 17, measured), which fits. Not confirmed.

While Active, the bond stays posted. Deregistering an Active adapter takes it off the family and puts back the previous module, if any.

## 3. Competition per family, 2026-11-01

Measured, `raw/api/wasm_all_2026-11-01.json` (all 49 registrations on the new registry), `raw/api/evalpool_status_<intent>_2026-11-01.json`, `GET /api/wasm?resolve=`.

### Registry

| Family | Registrations | Incumbent | Resolve on the `_GENERAL` child |
|---|---|---|---|
| CRYPTO_TRANSFER_VERIFY | none, ever | none | `served_by: null`, `routed: false` |
| WEATHER_FORECAST_VERIFY | none, ever | none | `served_by: null`, `routed: false` |
| CONTRACT_OBLIGATION_AUDIT | 5 | **id 900001**, active since 2026-10-31 16:00 UTC | `served_by: CONTRACT_OBLIGATION_AUDIT`, `routed: true` |

No registration targets `WEATHER_FORECAST` either, so nothing above `WEATHER_FORECAST_VERIFY` would serve it.

The contract incumbent is unusual. Id 900001 has author `0x71ca4df7...` (a Telegraph address: the same one sent registration 25), `wasm_runnable_url: "manual-seed"`, no `eval` block and `eval_score: null`. Its `registered_at` equals its `updated_at`. Ids 900002 to 900004 are the same on LLM_OUTPUT_EVALUATION, THREAT_INTELLIGENCE and TASK_EXECUTION_QUALITY. They look like Telegraph re-seeding its own champions as deltas after the full-model adapters were superseded (all the older ones were marked superseded at 2026-10-31 13:10:56 UTC). The one before it, id 19, won `first_canonical` at **89.29% on 28 pairs** on 2026-10-28. If 900001 is the same model re-exported, we would need about 91% or more on the round's sample, and the incumbent is re-scored on that same sample, so this is a guess.

The other entries on the family are Telegraph test runs: id 5 (binary 404), ids 7 and 13 (node bug, then executor 502), all deregistered.

Elsewhere, the only outside adapter author on the new registry is zkasuran (`0x8b224783...`, id 26 on THREAT_INTELLIGENCE), rejected at the remote check at 53.3%. The ten canonical adapters from 2026-11-01 are all from `0x3035476c...`, which hosts on Telegraph's own server `13.237.89.59`.

### Evaluation pool

| Child intent | Eligible rows | Contributors (eligible) | Hidden half / public half | Snapshot active from | Ready for a round |
|---|---|---|---|---|---|
| CRYPTO_TRANSFER_VERIFY_GENERAL | 83 | 2 (2) | 37 / 46 | epoch 1962 | **no**, needs 5 contributors |
| WEATHER_FORECAST_VERIFY_GENERAL | 484 (plus 58 `rate_limited`, 3 `near_duplicate`) | 3 (3) | 253 / 231 | epoch 1959 | **no**, needs 5 |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 138 (plus 48 `near_duplicate`) | 12 (8) | 65 / 73 | epoch 1956 | yes |

"Hidden / public" are the snapshot's `qualification` and `ranking` counts. The docs say the testing half is hidden and the ranking half is what miners see. The remote check uses 15 "public pairs", which we take to be the ranking half. Every family has far more than the 10 usable public pairs the remote check needs, so the remote check is not the bottleneck. The 5-contributor rule is. The prefixes themselves (`CRYPTO_TRANSFER_VERIFY` and so on) have empty pools; material sits on the child.

What that means for a registration made today:

- Crypto and weather: no incumbent, so 70% on the hidden sample wins. But the round cannot run until 2 (weather) or 3 (crypto) more contributors upload. The adapter would wait in `pending` with no deadline.
- Contract: a round can run at the next epoch, but against an incumbent near 89%.

## 4. Will our held-out number carry over?

Our improvement test (`evalpool/improve/RESULTS.md`) trained one pooled adapter on our 577 pairs across 8 intents, 5 folds, and scored it on our own held-out pairs. After longer training, per family:

| Family | Untrained to trained, three settings |
|---|---|
| CRYPTO_TRANSFER_VERIFY_GENERAL | 60% to 80%, 55% to 83%, 47% to 82% |
| WEATHER_FORECAST_VERIFY_GENERAL | 50% to 80%, 49% to 79%, 43% to 79% |
| CONTRACT_OBLIGATION_AUDIT_GENERAL | 63% to 78%, 63% to 85%, 47% to 75% |

Each of those rests on 60 to 86 pairs, so the 95% interval is roughly ±9 to ±11 points.

The node does not test on our pairs alone. The hidden sample is drawn from the testing half "evenly across contributors" (`contribute-evaluation-data.md`). Our share of each pool, measured with `GET /api/evalpool/submissions/mine` for our address (`raw/api/evalpool_mine_<intent>_2026-11-01_1150Z.json`):

| Family | Our eligible rows | Everyone else | Our share of rows | Contributors | Our share of a 30-pair sample, if drawn evenly |
|---|---|---|---|---|---|
| Crypto | 60 | 23 (one contributor) | 72% | 2 | about 15 of 30 |
| Weather | 86 | 398 (two contributors; fexx301 posted 300 pairs, `research/bounties.md`) | 18% | 3 | about 10 of 30 |
| Contract | 60 | 78 (seven contributors) | 43% | 8 | about 4 of 30 |

The other 78 contract rows are unchanged since 2026-10-29 (`research/reset-2026-10.md`: 78 eligible, 7 contributors, the same 48 `near_duplicate` count as on three other intents, which suggests one seeding script). The incumbent was very likely trained on material like it.

What carries over and what does not:

- On crypto, about half the sample would be our own style of question, which our test measured. The other half comes from one contributor whose 23 rows we have never seen. When the pool reaches 5 contributors, our share drops to about a fifth.
- On weather, two thirds of the sample is someone else's material, at least one set built from ECMWF forecasts checked against NOAA station data. Our 79% to 80% says little about those.
- On contract, almost all of the sample (about 26 of 30) is the seeded material. Our 75% to 85% on our own pairs is not evidence about it.
- A 30-pair round is coarse. One pair is 3.3 points. A model with a true 80% lands under 70% on 30 pairs about 6% of the time (binomial). The 15-pair remote check is coarser still: a true 80% model fails the 70% floor (11 of 15 needed) about one time in six.

We cannot rehearse the node's checks on its own pairs: pool rows are never shown back, public half included. What we can do before registering is score our held-out pairs through `adapterexec` (the engine the node uses, not PyTorch) and see whether the numbers hold. Telegraph's own adapters won at 83% to 100% on their pools, and the two accuracy failures on the new registry (ids 26 and 31, 53% and 60%) both came at the 15-pair remote check, not in the round.

## 5. Options for the HTTPS endpoint

Needs: a public HTTPS URL with no redirect, about 3 GB of RAM (measured) or 5 GB (docs), one fast CPU core, the 600 MB foundation files, and uptime from registration until the status leaves `pending`. Everything runs from Docker; nothing is installed on the host.

| Option | Cost | Setup effort | Uptime | Notes |
|---|---|---|---|---|
| This laptop plus a Cloudflare quick tunnel (`cloudflared tunnel --url http://localhost:8080`, run from the `cloudflare/cloudflared` image) | free, no account | 30 min | only while the laptop is on, awake and the tunnel process lives | The URL (`*.trycloudflare.com`) is random and dies with the process, and the URL is on chain, so a restart means a dead registration. Measured: zkasuran's id 26 used trycloudflare and the node reached it (the adapter then failed on accuracy). Telegraph's own test address used 127.0.0.1 and trycloudflare tunnels for ids 1 to 4 (`research/reset-2026-10.md`). Good for a 2-hour check. |
| This laptop plus ngrok or Tailscale Funnel | free | 30 to 45 min | same as above | Needs an account and a login, which this task did not do. Gives a stable name, so a restart does not break the URL. Telegraph's own ngrok attempts (ids 7, 13) failed with 502, from their backend, not ngrok. |
| Hugging Face Space, Docker SDK, free CPU tier | free, account needed | 1.5 to 2 h | always on while in use; HF says free Spaces sleep after about 48 h with no traffic (not checked today) | HF lists the free tier as 2 vCPU and 16 GB RAM (not checked today). Stable `https://<user>-<space>.hf.space` URL. The 600 MB foundation goes in the image or is fetched at start. A sleeping Space answers the first request slowly; a `5xx` is retried, so it may survive that. |
| Small VPS (for example Hetzner, 4 vCPU and 8 GB) with Caddy for TLS on an `sslip.io` name, the same pattern Telegraph uses (`adapter-exec.13.237.89.59.sslip.io`) | a few euros a month, billed by the hour, so cents for one day (prices from memory, not checked today) | 1.5 to 2 h | always on | Most reliable. Needs an account and a card. The engine is single-threaded, so 2 vCPU is enough; RAM is what to size for. |
| Oracle Cloud Always Free (ARM) | free, card needed | 2 h | always on | ARM. The docs say bit identity across different CPUs "is not claimed", and the confirmation step demands identical bits, so a non-x86 executor is a risk. Avoid. |
| Anjoman or Telegraph hosting | none exists | | | The Evaluate page takes links only (bundle, 2026-11-01). Telegraph hosts its own adapters on `13.237.89.59`; nothing suggests it offers that to others. |

Render's and similar free tiers (about 512 MB RAM) are too small.

The CPU question applies to every option. The validator re-scores on its own machine and wants identical bits. Telegraph's executor and node may well be on the same type of AWS box. The engine is WebAssembly with no fused multiply-add and a fixed operation order, which should give the same bits on any x86-64 CPU, but nobody claims it. If the check fails with `remote score mismatch`, the bond is locked until we deregister and the attempt is spent.

## 6. Recommendation

**Do not register on contract first.** It is the only family where a round can run today, but we would be up against Telegraph's own model at about 89% on material that is mostly theirs, and our evidence is 75% to 85% on our own pairs. Expect a loss.

**Crypto first, when its pool reaches 5 contributors. Weather second.** Crypto has no incumbent, a 70% bar, the largest share of our own material (72% of rows), our best held-out score (80% to 83%), and nobody else has claimed bounty #148. Weather has no incumbent either and is one contributor closer to ready (3 of 5), but two thirds of a sample would be other people's material.

The catch for both: neither can be decided until more people contribute. A registration made now would wait in `pending`, and the docs ask us to keep the endpoint up for all of that time. So:

1. Now: train a crypto adapter (and a weather one) on all our pairs, export, run `adapterbuild lora` with the foundation, run `adapterexec` locally and score our own held-out pairs through it to confirm the numbers survive the engine. No money, no registration.
2. Get the tokens in advance: Sepolia ETH from a faucet, then mint, swap and approve. About 30 minutes once ETH arrives.
3. Watch `GET /api/evalpool/status?intent_id=CRYPTO_TRANSFER_VERIFY_GENERAL` (and weather) for `eligible_submitters` 5. Then host the package, start the endpoint, register.
4. Keep the endpoint up until the status is `active` or `rejected`, then stop it.

If the hackathon needs an Active adapter before those pools fill, the only family that can be decided now is contract, and we would be paying the effort to probably lose.

### Effort and money

| Step | Hours |
|---|---|
| Train one family adapter, fix the tokenizer file, export, `adapterbuild lora` with foundation check | 1 |
| Run `adapterexec` locally on our held-out pairs, compare with the training-time scores | 1 |
| Package hosting (a public GitHub repo pinned to a commit) | 0.25 |
| Endpoint: quick tunnel 0.5, or a Space or VPS 2 | 0.5 to 2 |
| Faucet, mint, swap, approve, dry run, register | 0.5 to 1 |
| Watching the check, mostly waiting | 1.5 |
| **Total per family** | **about 5 to 7 hours**, of which about 2 are waiting |

Money: zero on the testnet for tokens and gas. A VPS for a day costs cents; a free tunnel or Space costs nothing. A faucet that wants a mainnet balance would need about 0.001 real ETH, a few dollars, if the free ones fail.

### Risks

- The 5-contributor rule. We do not control when crypto or weather becomes ready. It could be days or never.
- Small samples. 15 pairs at the remote check and 30 in the round. A true 80% model fails one of the two floors about 22% of the time (binomial: 16% at the remote check, 6% in the round). At a true 75%, about 45%.
- Other people's material. On a ready pool, most pairs are not ours. Our held-out score is measured on ours.
- Bit identity. Our executor runs on a different CPU from the validator. A `remote score mismatch` locks the bond until we deregister.
- A Foundation Model update supersedes every adapter built for the old hash; an Active adapter could be taken off and need a new registration.
- The tokenizer file that `train_adapter` saves fails `export_adapter`'s own check. The workaround is simple, but it shows the kit is fresh (the Foundation release is from 2026-10-31).
- Docs and the live system disagree in several places (plain HTTP accepted, the Anjoman form now has the runnable field, `bond_amount` shows 0 though the bond is taken, executor RAM 1.8 GB against 5 GB). Things may change during the season, as the epoch went from 5 minutes to 1 hour in three days.

### Open questions only Telegraph can answer

1. Must the runnable endpoint stay up after the remote check and confirmation pass, while the round waits for 5 contributors? Is it ever called again for a registration that is already Active?
2. Is a rejected registration's bond released automatically, or only after `deregisterEntity`?
3. What is the incumbent id 900001 on CONTRACT_OBLIGATION_AUDIT, and what win rate does it get? It has no `eval` record.
4. On the Anjoman email path ("sponsored registration"), who posts the $5 bond?
5. Is a different CPU (another x86-64 host, or ARM) expected to reproduce the engine's bits? The docs say it is not claimed.
6. Is the `tokenizer.json` that `train_adapter` writes meant to fail `export_adapter`'s hash check?
7. Are the 15 public pairs of the remote check drawn from the ranking half, and evenly across contributors like the hidden sample?
8. Does the binary download follow redirects (for GitHub release assets)?
