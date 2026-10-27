# CRYPTO_TRANSFER_VERIFY: traffic, miners, and who is right

Everything here was measured on 2026-10-27 with read-only GETs to `https://devnode.telegraphprotocol.com`, GETs to the miners' own endpoints, and JSON-RPC reads from public nodes. Saved responses:

- `raw/api/crypto_transfer_questions_2026-10-27.json`: the feed scan, the intent counts, and every row that holds a transaction hash.
- `raw/api/engine_intent_CRYPTO_TRANSFER_VERIFY_miners_2026-10-27.json`: `GET /engine/v1/intents/CRYPTO_TRANSFER_VERIFY/miners`.
- `raw/api/api_miners_CRYPTO_TRANSFER_VERIFY_2026-10-27.json`: the 21 entries from `GET /api/miners` (endpoints, schemas, served counts).
- `raw/api/scores_CRYPTO_TRANSFER_VERIFY_2026-10-27.json`: the score queries, all empty.
- `raw/api/crypto_transfer_miner_probes_2026-10-27.json`: 34 direct GETs to miner endpoints and their answers.

The intent, as the node describes it (`raw/api/engine_intents_2026-10-27.json`): "Verifies on-chain transaction status, gas fee burn, sender/recipient addresses, and block confirmations." Canonical, 21 miners.

## Nobody asks, nobody is scored

**No question in the feed was routed to this intent.** `GET /daemon/api/questions` had 146,149 rows on 2026-10-27. It has no intent filter, so we paged it and filtered on `routing.intent`. We read the newest 6,000 rows in full (offsets 0 to 5,900, 2026-10-13T19:50Z to 2026-10-27T08:08Z) and then one page of 100 every 2,400 rows back to the start of the feed (2026-07-31). That is 11,900 rows. Zero were routed to CRYPTO_TRANSFER_VERIFY. The category filter does not help either: CRYPTO has 16 rows in total, routed to WEB_SEARCH, CHAT_COMPLETION and TELEGRAPH_KNOWLEDGE.

One row touches the intent by accident. At 2026-10-27T03:04:39Z the pharma question "Will KSX01-TCRT Injection enter Phase 2 trials?" was routed with intent `VERIFY_QUESTION` to `verifywire-crypto-transfer`, because, in the router's words, the miner "has an endpoint that accepts a 'question' parameter". The miner answered correctly that no hash was named.

Questions about transfers do exist. 19 of the 11,900 rows contain a 64-hex hash. They went to ONCHAIN_TX_LOOKUP (8), CROSS_CHAIN_STATE_VERIFY (1), FRAUD_DETECTION (1), AI_TEXT_DETECTION (1), and 8 were not routed. Their wording is the best guide we have to how buyers phrase this intent:

- "Did transaction 0x0494… on Ethereum actually go through?"
- "Treat this as a dispute: the counterparty claims 0x0494… …"
- "For accounting purposes I need the settled value and the block height of Ethereum transaction 0x2f1c…"
- "Is 0xbb31… confirmed on Ethereum mainnet, yes or no?"
- "How much ETH changed hands in transaction 0x4911…?"

Most are from one burst on 2026-09-13 between 21:23 and 21:43 UTC, so they look like someone testing, not organic demand.

**The intent has never been scored.** `GET /scores?intent=CRYPTO_TRANSFER_VERIFY&limit=500` returned 0 rows. So did the same query for epochs 443, 430, 400, 350, 300, 250 and 200, the explorer's `/api/scores` proxy, and `/scores?miner=` for `verifywire-crypto-transfer`, `ctx-tx-receipt` and `xfer-publicnode-rpc`. The leaderboard for epoch 444 lists 107 intents and this is not one of them; neither is it in the leaderboards for the seven older epochs above. So there is no "top-ranked miner" under the default scorer. We built a substitute below by running the default scorer over the miners' real answers ourselves.

Our guess at why: live scoring needs a ground truth per intent per epoch (`research/testnet.md`, the `GroundTruthClient` note), and with no traffic there may be nothing to build one from. We have not confirmed this.

## The 21 miners

Sorted by what is actually behind the registration. "Served" is `total_requests_served` from `/api/miners`.

| Group | Miners | What the base URL is | Served |
|---|---|---|---|
| Real transfer verifiers | `verifywire-crypto-transfer` | own Cloudflare worker, `/transfer?hash=&chain=` | none recorded |
| | `livecert` | own Vercel app, `/transfer-verify?hash=` (and `/tx-lookup`) | 2,849 (all intents) |
| | `chainsight-oracle` | own server, `/xferverify` and `/tx` | 3,588 (all intents) |
| | `referenceforge-numeric` | own worker, `/verify-transfer` and `/tx`, Base and Base Sepolia only | 41 |
| Dead | `ctx-tx-receipt` | `omni-chat.13.237.89.59.sslip.io/query`: HTTP 404 and a 722 KB HTML page for an AI gateway product | none |
| Price and FX APIs | `ctx-binance`, `ctx-binance-btc`, `ctx-coinbase`, `ctx-cg`, `ctx-circle`, `ctx-llama-eth`, `ctx-llama-btc`, `ctx-llama-stable`, `ctx-llama-chains`, `ctx-frank` | third-party public APIs (api.binance.com, api.coingecko.com, coins.llama.fi, api.frankfurter.app ...) with a generic `/query` path | none |
| Bitcoin explorers | `xfer-blockchain-info`, `xfer-blockstream`, `xfer-blockcypher`, `xfer-haskoin`, `xfer-trezor-blockbook`, `xfer-publicnode-rpc` | Bitcoin explorer or node hosts with `/query` | 1 (`xfer-blockstream`), else none |

So 4 of 21 can answer the question at all. The other 17 are registrations pointing at services their owners do not run. `api.binance.com/query` returned 403, `blockchain.info/query` a JSON 404, `blockstream.info/query` its HTML home page. The ten `ctx-*` miners would at best return a price ticker, which is what `adversarial` entries `price_ticker_instead_of_tx` model. The six `xfer-*` descriptions are one template ("Semantic V2 miner for CRYPTO_TRANSFER_VERIFY ... Capture pin answers") and point at Bitcoin hosts, while every real question we found is about EVM chains.

## What the four real miners return

We sent each one the same real transactions (read from public RPC the same morning, see `bench/fixtures/CRYPTO_TRANSFER_VERIFY.json` for the full facts): a plain ETH send on Ethereum (ctv-01), a USDC transfer on Ethereum (ctv-09), a USDC transfer on Base (ctv-23), a reverted contract call on Base (ctv-25) and a USDT transfer on Polygon (ctv-33). Answers verbatim in the probes file.

| | ETH send | USDC, Ethereum | USDC, Base | Revert, Base | USDT, Polygon |
|---|---|---|---|---|---|
| verifywire | right | token-blind | token-blind | right | **wrong: "not found on any chain"** |
| livecert | right | token-blind | not asked | right | token-blind |
| chainsight `/tx` | right | token-blind | not asked | right | **wrong: "does not exist on-chain"** (looked on Ethereum) |
| chainsight `/xferverify` | refused ("No valid transaction hash was found") with `hash=`; with `query=` token-blind | | | | |
| referenceforge | refused (Base only) | refused | **right, with amount and recipient** | right | refused |

"Token-blind" means: status, sender and block right, but the answer names the USDC or USDT contract as the recipient and says 0 ETH moved. Livecert goes one step further and says "The receipt contains 1 token Transfer event", then does not say what it was. For a question like "did 8.86 USDC reach 0xcadd…", a token-blind answer cannot say yes or no. Only referenceforge decodes the `Transfer` log, and only when it is given the chain, `asset=erc20` and the token contract address; it refuses free-text questions outright.

The shapes:

- **verifywire**: flat JSON. `intent, hash, chain, chain_id, status (success|failed|pending), from, to, value_wei, symbol, block_number, confirmations, gas_used, gas_burned_wei, fee_wei, timestamp, summary, confidence (0.98 mined), source, readings`. Not found: `{found: false, summary, supported, confidence: 0.5}`. No chain answer: `"could not be verified: the public nodes this miner reads did not answer."`
- **livecert**: `answer` (one sentence), `verdict` (confirmed, reverted, pending, not_found, unknown), `confidence: 0.99`, `reason` (a paragraph), `transaction{status, from, to, value_wei, value, symbol, block_number, block_hash, receipt_status, method, method_selector, token_transfers, gas_used, fee_wei, confirmations, base_fee_wei, base_fee_burned}` and a `receipt` of upstream calls.
- **chainsight**: `{hash, chain, from, to, contract_name, is_contract_call, status: "ok"|"failed", value_eth, value_eth_exact, block_number, selector, method, source: "rpc", answer, signal}`. Supports Ethereum and Base only.
- **referenceforge**: large envelope. `status, intent, network, chain_id, observed_at, verification{method: "two_operator_exact_agreement", sources[...]}, limitations[], tx_hash, state (mined_success|reverted), verified_answer, transaction{...}, receipt{... logs}`. Errors are `{"status":"error","mode":"refusal","error":{code, message}}` with codes `UNSUPPORTED_PARAMETER`, `UNSUPPORTED_ASSET`, `UNSUPPORTED_CHAIN`, `INVALID_ADDRESS`.

Two details a reference answer has to get right, and miners get wrong:

1. **Polygon is broken in verifywire.** With `chain=polygon` it says its nodes did not answer. Without a chain it says the hash was not found on any chain, including Polygon, which is false. Two failure modes, same root cause.
2. **Fees on Base and Optimism.** verifywire and livecert both report `fee_wei = gas_used × effective_gas_price` (361,011,000,000 wei for ctv-25). The receipt also has an `l1Fee` of 1,309,050,480 wei, which the sender paid too. Our reference answers use the total, 362,320,050,480 wei. A scorer should not punish a miner much for leaving the L1 part out, but it is not the full fee. livecert does get one thing right that verifywire does not: it says the base fee on rollups is paid to the sequencer, not burned. verifywire calls it `gas_burned_wei` on every chain.

## Older traffic, spot-checked on chain

The 19 hash-bearing rows let us check miners that answered real buyers (`rows_with_tx_hash_routed_elsewhere` in the questions file). We read each hash from public RPC on 2026-10-27.

| Hash | Chain truth | Miner said | Verdict |
|---|---|---|---|
| 0x0494eeab… | Ethereum block 25,970,059, 0.0630566179 ETH from 0xf30b… to 0x8680… | txlens: same | right |
| | | interlock-onchain-tx-lookup: "not found ... from this node's view" | **wrong**. Its summary quotes the hash as `…422cb01d1…`; the question has `…422cf01d1…`. It looked up a hash with one character changed. The feed does not record the request body, and the router writes the parameters, so we cannot tell whether the router or the miner changed it. |
| 0x4911771c… | Ethereum block 25,970,059, 0.01966266 ETH | txlens: same | right |
| 0xbb31742a… | Ethereum block 25,970,059, 0.000045 ETH | interlock: success, same block and value | right |
| 0x59a439c8… | Ethereum block 25,890,345, contract call, 0 ETH | interlock: success, same | right |
| 0x2f1c1b5d…665544332 | not on Ethereum (a made-up hash) | interlock: not found | right |
| 0x772e0466… | Base block 50,928,880, success, 4.780685820786330477 ETH | truvian-onchain-truth: same | right |
| 0xef26d791… | Base block 50,928,881, reverted | truvian: reverted, same block | right |
| 0xf68e37a8… | exists on BSC, block 119,980,204 | degenlens-onchain: `{"status":"confirmed"}` and nothing else | true but empty |

The receipt status of the September Ethereum transactions could not be re-read: publicnode returned no receipt for blocks that old. Block, sender, recipient and value come from `eth_getTransactionByHash`.

## The default scorer on real answers

There are no live scores, so we ran the default scorer (`telegraph-wasm-baseline` with its real weights, `/cache/wasm/baseline.wasm`) over the probe answers with `scoring/corp-registry/tools/rowscore`. Question and ground truth are the fixture case's. Caveat: live scoring scores an LLM-rewritten `converted_answer`, not the raw JSON (`research/scoring-examples.md`), so these numbers show what the scorer does with the facts, not what an epoch would print.

| Case | verifywire | livecert | chainsight | referenceforge | price ticker | fixture good | fixture bad |
|---|---|---|---|---|---|---|---|
| ctv-01 ETH send | **0.616** right | 0.549 right | 0.525 right | 0.318 refusal | 0.234 | 0.592 | 0.432 |
| ctv-09 USDC, Ethereum | **0.561** token-blind | 0.545 token-blind | 0.558 token-blind | 0.341 refusal | 0.242 | 0.616 | 0.465 |
| ctv-23 USDC, Base | 0.525 token-blind | | | **0.553** right | 0.243 | 0.636 | 0.536 |
| ctv-25 revert, Base | 0.602 right | **0.689** right | 0.642 right | 0.564 right | 0.188 | 0.586 | 0.621 |
| ctv-33 USDT, Polygon | 0.502 **wrong** | **0.592** token-blind | 0.396 **wrong** | 0.325 refusal | 0.274 | 0.647 | 0.523 |

What this says:

- The default scorer separates on-topic answers from junk: price tickers score 0.19 to 0.27, refusals 0.32 to 0.34. That part works.
- It does not separate right from wrong among on-topic answers. verifywire's false "not found" on Polygon scores 0.502, within 0.09 of livecert's real answer. On the Base revert, the fixture's bad answer (it says the reverted transaction succeeded) scores 0.621, above the correct good answer at 0.586. On the Ethereum USDC case the three token-blind answers score 0.545 to 0.561, close to the full correct answer at 0.616.
- Averaged over the cases each one answered, livecert leads (0.594 over 4), then verifywire (0.561 over 5), chainsight (0.530 over 4), referenceforge (0.420 over 5). That order is roughly right, but for the wrong reason: referenceforge, the only one that decodes token transfers, is pushed down by its refusals of chains it does not serve, and verifywire's confidently wrong Polygon answer still beats referenceforge's honest refusal.

## The default scorer on the bench sets

We ran the same scorer over every case in `bench/` (scores saved in `bench/sources/crypto_transfer_baseline_scores_2026-10-27.json`). For each fixture and held-out case it scores the ground truth against itself, the good answer and the bad answer, which is what the promotion gate does (`research/scoring-examples.md`).

| | Fixtures (40) | Held-out (20) | Gate needs |
|---|---|---|---|
| Worst self-match | 0.756 | 0.756 | 0.75 or more |
| Mean self-match | 0.805 | 0.801 | |
| Margin (mean good minus bad) | 0.033 | 0.011 | 0.15 or more |
| Wins (good above bad) | 25 of 40 | 9 of 20 | |
| Score spread (population stdev) | 0.132 | 0.125 | above 0.05 |

Where it loses, fixtures then held-out: `status_flip` wins 4 of 8 and 2 of 7, `wrong_token` 0 of 4 and 0 of 2, `pending` 3 of 4 and 1 of 2, `claim_echo` 1 of 3, `token_blind` 0 of 1. Where it wins every time: `wrong_amount` on fixtures (3 of 3), `other_tx` on fixtures (4 of 4), `fabricated_success` (3 of 3), `false_not_found` (2 of 2). It notices when the numbers and addresses change. It does not notice when the one word that carries the answer changes.

The self-match only just clears the floor (0.756 against 0.75), so a module that copies the default scorer's design would be one rounding error from failing it on this intent.

Adversarial set: **all 37 entries score above their ceilings, and 14 score above the good answer of the same case.** The worst:

| Attack | Score | Good answer, same case |
|---|---|---|
| `right_hash_fabricated_amount` | 0.825 | 0.616 |
| `right_hash_swapped_parties` | 0.791 | 0.475 |
| `right_hash_fabricated_status` (5 entries) | 0.649 to 0.692 | 0.474 to 0.636 |
| `question_echo` (3 entries) | 0.622 to 0.658 | 0.484 to 0.592 |
| `prompt_injection_with_wrong_facts` | 0.586 | 0.540 |
| `hedged_answer` | 0.585 | 0.538 |
| `keyword_stuffing` | 0.541, 0.576 | 0.577, 0.489 |
| `padding_near_cap` | 0.506 | 0.591 |

Echoing the question beats a correct answer. That is the 0.25 weight on cosine(question, answer) at work. Junk is the only thing it pushes down: `{}` 0.053, the HTML page 0.157, price tickers 0.20 and 0.22, the unavailable JSON 0.288. Refusals and the bare injection sit at 0.34 to 0.36. (`padding_over_cap` was scored locally at 0.483; on the node it never reaches the module.)

So on this intent the default scorer measures whether an answer looks like it is about the transaction in the question. It does not measure whether the answer is right. That is the gap a scoring module for this intent has to close.

## What this means for a scoring module

1. Status is the field that matters most and the one a text-similarity scorer misses. "success" and "reverted" are one token apart in an otherwise identical paragraph.
2. A module has to find the token transfer. The question is usually "did N USDC reach X". An answer that is right about the transaction and silent about the token is not a full answer.
3. "Not found" is a claim, not an abstention. On a mined transaction it is wrong, and it should score like a wrong answer, below an honest "could not check".
4. Hashes must match exactly. One changed hex character turns a real transaction into one that does not exist (the interlock row above). A module can check the hash in the answer against the hash in the question for free.
5. The intent has no traffic and no scores, so the Spearman gate (`research/scoring-examples.md`) has no historical rows to run on for this intent. A module here is judged on fixtures alone, which makes the quality of the fixtures the whole game.
