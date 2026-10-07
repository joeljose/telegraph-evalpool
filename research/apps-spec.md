# Apps and agents: buying intelligence from Telegraph

Sources: `raw/docs/using/*.md` and `raw/docs/troubleshooting.md`, mirrored 2026-10-07. Other files are named where used. Base URL for everything below: `https://devnode.telegraphprotocol.com` (Base Sepolia testnet).

## Pick a rail

From `raw/docs/using/inference-paths.md`:

| | HTTP `ask` | HTTP `ask/{id}` | WS `ask` | WS `subscribe` | ERC-8183 job | On-chain miner request |
|---|---|---|---|---|---|---|
| Who picks the miner | Engine LLM router | You | Engine LLM router | n/a, pushed | Protocol, by intent | You |
| You need | USDC + x402 client, or funded escrow | same | wallet + at least $1 escrow | wallet + at least $1 escrow | USDC in escrow | gas |
| Price | floor x multiplier | floor x multiplier | flat $0.01 | per signal, floor x multiplier | `jobBasePrice` (1 USDC) x multiplier | gas only |
| Answer | in response | in response | stream events | pushed per Daemon cycle | callback + state | callback |
| Sync | yes | yes | yes | no | no | no |
| Concurrency | many | many | per connection | one subscription per wallet | many | **one at a time, protocol-wide** |

Plus two free read paths: the Daemon feed (`/daemon/api/questions`) and the MCP server's daemon tools. The Daemon feed is not inference; you cannot ask it your own question.

## Free discovery (no payment, no auth)

| Endpoint | Returns |
|---|---|
| `GET /api/miners` | All loaded miners: `id`, `slug`, `name`, `endpoints` (path, method, schema), `supported_intents`, `activation_status`, `min_price_usdc`. Filters `?intent=`, `?status=`, `&limit=`. |
| `GET /api/miners/{registrationId}` | One registration, including rejected ones. |
| `GET /engine/v1/intents` | Canonical intents, description, `miner_count`. |
| `GET /engine/v1/intents/{intent}/miners` | Miners competing for one intent. |
| `GET /miner-dispatcher/openapi.json` (or `.yaml`) | OpenAPI of every miner endpoint. |
| `GET /engine/v1/signal/{hash}` | Any past call by `signal_hash`, with the payload it was hashed over, so you can re-derive the hash. |
| `GET /status` | Node `publicKey`. |
| `GET /daemon/health` | `{"status":"ok","time":...}` |

Miner `id`s are "not stable over time". Always read them from `/api/miners`.

## HTTP Engine

### Auto-routed

```
POST /engine/v1/ask
{"query": "What is the current weather in London?", "context": {...optional, merged into the routed request body}}
```

Response: `miner_id`, `miner_name`, `endpoint`, `result` (miner's raw JSON, shape varies, null-check it), `cost_usd`, `duration_ms`, `timestamp`, `reasoning`, `intent`, `signal_hash`, `warnings`. The field must be `query`; anything else is refused with `400 invalid request body` **after** payment is accepted (escrow nonce spent). A fallback miner is lined up, so this path never blocks on predicted failure; it attaches `warnings` instead. (`raw/docs/using/engine-ask.md`, `raw/docs/using/escrow-inference.md`)

### Direct

```
POST /engine/v1/ask/{minerId}
{"method": "POST", "endpoint": "/chat", "payload": {...}, "acknowledge_warnings": false}
```

`method`, `endpoint`, `payload` required. For GET, `payload` becomes query params. No `reasoning` or `intent` in the response. If the node predicts the call will fail (size limits, the miner's rate limit is spent), it returns **`422 request is predicted to fail`** with `warnings` and a `proceed_anyway` hint, and you are not charged. Resend with `"acknowledge_warnings": true` to force it.

The payment gate runs first, so an unknown miner or bad body still returns `402` until you pay. You are not charged when it then fails, but you cannot probe shapes for free.

## Paying with x402 (`exact` scheme)

(`raw/docs/using/x402-inference.md`)

1. Call without payment, get `402`. The `PAYMENT-REQUIRED` header is base64 JSON with `x402Version: 2` and `accepts[]`:
   - EVM: `scheme: exact`, `network: eip155:84532`, `asset: 0x036CbD53842c5426634e7929541eC2318f3dCF7e`, `amount: "10000"` (6 decimals, $0.01), `payTo` (the Diamond), `maxTimeoutSeconds: 60`, `extra: {name: "USDC", version: "2"}`.
   - Solana Devnet: `network: solana:EtWTRABZaYq6iMfeYKouRu166VU2xqa1`, asset `4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU`, `extra.feePayer`.
   - The response body has a shorter human summary (`price: "$0.01"`), not enough to sign with.
2. Sign with an x402 client. The signature is EIP-712 over the USDC token domain (EIP-3009 `TransferWithAuthorization`, per `raw/docs/using/mcp-server.md`). Token domain name must be `"USDC"`, not `"USD Coin"`, or you get `invalid_exact_evm_signature` (`raw/docs/troubleshooting.md`).
3. Retry the same request with header `PAYMENT-SIGNATURE: <base64 payload>`. The node verifies through the PayAI facilitator.
4. Response headers: `PAYMENT-RESPONSE` (settlement proof) and `X-TELEGRAPH-RECEIPT` (base64 JSON: `receipt_hash`, `rail: "x402"`, `payer`, `miner`, `intent`, `amount_uusdc`, `epoch_id`, `settlement: "onchain"`, `chain`, `tx_hash`, `timestamp`). Solana receipts have `epoch_id: 0`.

Key on `receipt_hash`, not `tx_hash`: the facilitator batches payments (the docs measured 40 payments in 25 transactions).

SDK, as documented:

```js
import { wrapFetchWithPayment } from "@x402/fetch";
import { createSigner } from "@x402/evm";
const fetchWithPayment = wrapFetchWithPayment(fetch, createSigner(process.env.EVM_PRIVATE_KEY));
const res = await fetchWithPayment("https://devnode.telegraphprotocol.com/engine/v1/ask", {
  method: "POST", headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ query: "What is the current price of Bitcoin?" }),
});
```

Packages: `@x402/fetch`, `@x402/core`, `@x402/evm`, `@x402/svm` (repo `github.com/x402-foundation/x402`). **Node.js 20+**; on Node 18 every payment fails with `Crypto API not available`. Testnet USDC from `https://faucet.circle.com`.

## Paying from escrow (`escrow` scheme)

(`raw/docs/using/escrow-inference.md`)

Deposit once, then each call is a signed message, settled in one batch per epoch. No facilitator, no per-call transaction. Same endpoints as x402.

1. Fund: `USDC.approve(DIAMOND, amount)` then `EscrowFacet(DIAMOND).depositUSDC(amount)`. No minimum for HTTP. `depositUSDCFor(beneficiary, amount)` funds someone else. Read `escrowBalance(addr)`, `effectiveBalance(addr)`, `agentDebt(addr)` (the WebSocket page says `escrowBalance` is the only getter; the escrow page lists all three, so check the ABI).
2. Get a `402`, take the `accepts[]` entry with `scheme: "escrow"`. Its `extra.message` is the template:

```
Telegraph Escrow Payment\n\nWallet: {from}\nPay To: 0x5a2324aa…\nAmount: 10000 uUSDC\nResource: /v1/ask\nNonce: {nonce}\nValid After: {validAfter}\nValid Before: {validBefore}
```

3. Fill it with a **lowercased** `from`, sign with `personal_sign` (EIP-191), and send base64 JSON in **`X-PAYMENT`** (not `PAYMENT-SIGNATURE`):

```json
{"x402Version":2,"scheme":"escrow","network":"eip155:84532",
 "payload":{"signature":"0x…","authorization":{"from":"0x…lowercase","to":"0xdiamond","value":"10000","validAfter":"…","validBefore":"…","nonce":"unique"}}}
```

Rules: `value` exactly the quote; `to` is the Diamond; window at most **2 minutes**; nonce never reused (spent once the signature verifies, even if then refused for balance); `resource` is the in-engine path (`/v1/ask`, no `/engine`).

4. Receipt in `X-PAYMENT-RESPONSE`: `rail: "escrow"`, `settlement: "epoch"`, `chain: "telegraph"`, no `tx_hash`.

Refusals are `402` with `reason`: `costs N uUSDC, authorization offers M`, `already been used`, `expired at` / `not valid yet`, `valid for …; the maximum is 2m0s`, `escrow pays the diamond at`, `signature is from …, not authorization.from`, `insufficient escrow for delivery: committed=… + price=… > available=…`, `delivery suspended: outstanding debt of`.

Withdraw: `requestWithdraw(amount)`, wait **4 hours**, `executeWithdraw()`, or `cancelWithdraw()`.

The docs include a complete viem implementation and a bash smoke test in `raw/docs/using/escrow-inference.md`.

## WebSocket

(`raw/docs/using/websocket-signals.md`)

```
wss://devnode.telegraphprotocol.com/engine/ws?wallet_address=0xYou
-> {"action":"auth_wallet"}
<- {"type":"wallet_challenge","data":{"nonce":…,"message":"Telegraph Protocol\n\nSign to verify wallet ownership.\n\nWallet: …\nNonce: …\nIssued: …"}}
-> {"action":"wallet_verify","signature":"0x…"}   (personal_sign of message, within 15 s)
<- wallet_verified, then connected (or close if escrow < 1.00 USDC)
```

Anonymous connections get a `connected` greeting first and can only `ping` and `list_subnets`. Match replies on `type`, not order.

Actions: `subscribe`, `unsubscribe`, `list_subscriptions`, `list_subnets`, `ask`, `ask_direct` (`subnet_id`, `method`, `endpoint`, `payload`, `acknowledge_warnings`), `ping`.

- `subscribe`: `{"intents":[…], "spend_limit_usdc": 500000, "category":…, "min_interest":…, "max_per_hour": 60}`. `spend_limit_usdc` required, μUSDC, per session, resets on resubscribe or reconnect. One subscription per wallet; resubscribing replaces it.
- Pushed `result` messages carry `subscription_id`, `intent`, `category`, `question`, `routing`, `execution`, `fired_at`, then a `receipt` message (`rail: "ws"`).
- Each pushed signal is charged at floor x multiplier against escrow, settled at epoch end. If escrow runs dry, signals are skipped silently. If the session spend limit would be crossed, you get `limit_reached`, the subscription is cancelled and the socket closed.
- `ask`/`ask_direct` cost a flat $0.01 each from escrow, checked before every call, not counted against `spend_limit_usdc`.
- Signals arrive in batches per Daemon cycle (3 h, see `research/protocol.md` on the 30 min disagreement), so an empty socket for minutes is normal.

## On-chain: ERC-8183 jobs

(`raw/docs/using/erc8183-jobs.md`)

```
createJob(bytes32 intentId, (address[],uint256[],string[],bool[]) params, address callback) returns (uint256)
```

- `intentId = keccak256("STORM_ALERT")` to let the protocol pick, or a miner's registration `intentId` (field 5 of `getMiner`) to pin one.
- Price is `getJobBasePrice()` (1 USDC on testnet) x multiplier, debited from escrow; reverts `insufficient escrow balance`. Fee 2%: `minerPayment 980000`, `protocolFee 20000`.
- `OnChainData` layout comes from the target miner's YAML `on_chain.request`. Chat: `strings[0]` model, then role/content pairs; `integers[0]` max_tokens, `bools[0]` stream, `bools[1]` logprobs, trailing float string temperature.
- Callback optional (zero address allowed); if set must have code. `subnetMessage(uint256 jobId, bool success, OnChainData response, string errorMessage)`. Called inside `try/catch` after the DEX swap, with little gas left. **Keep it to one storage write.** Revert or out-of-gas is swallowed and the miner is still paid.
- `success` is always true; failures never call back. A job left in `Funded (0)` for more than a minute or two has failed. `cancelJob(jobId)` refunds.
- Reads: `getJob(uint256)((address,bytes32,address,uint256,uint256,uint256,uint8,uint256))` (note double parentheses), `getJobOutput(uint256)(bytes32)`. Events `JobCreated(jobId, agent, intentId, callback)`, `JobTerminal(jobId, fee, minerPaid)`.
- A broad intent like `CHAT_COMPLETION` has about ten competing miners; a model string only one accepts leaves the job unresolved.

## On-chain: direct miner requests

(`raw/docs/using/onchain-miner-requests.md`)

```
outboundSubnetMessage(uint256 subnetId, string endpoint, (address[],uint256[],string[],bool[]) params, address callback) payable returns (uint256)
```

- `subnetId` is the `/api/miners` numeric `id`. The miner must have `on_chain.request` in its YAML. The docs list ids 18, 34, 104, 109, 110, 114 to 118, 200, 202.
- Gas only; ETH sent goes to the gas subsidy pool.
- Callback mandatory and must not revert (here a revert kills the delivery tx). Failures arrive with `success = false`.
- **One outstanding request across the whole protocol.** Check `getSubnetRequest(id)` for `processed = true` before sending the next. The documented run took about three minutes end to end.
- Event `SubnetRequestOut`, delivery event `SubnetResponseIn(id, success, response, errorMessage)`.

## MCP server

(`raw/docs/using/mcp-server.md`)

`github.com/telegraphprotocol/Telegraph-MCP`, Node 20+, stdio transport. `npm install && npm run build`, then point any MCP client at `dist/index.js` with env `TELEGRAPH_NODE_URL`, `TELEGRAPH_ENGINE_URL`, `TELEGRAPH_DAEMON_URL`, `TELEGRAPH_EVM_PRIVATE_KEY` (and/or `TELEGRAPH_SOLANA_PRIVATE_KEY`), optional `EVM_NETWORK`, `SVM_NETWORK`, `REFRESH_INTERVAL_MS` (default 300000).

Tools: `tg_node_status`, `tg_node_list_subnets`, `tg_engine_list_subnets`, `tg_engine_ask` (x402 ~$0.01), `tg_engine_ask_subnet`, `tg_daemon_health`, `tg_daemon_categories`, `tg_daemon_questions`, plus one auto-generated tool per miner endpoint named `tg_<slug minus bittensor-snN->_<path>` with `/` and `-` turned into `_` (e.g. `tg_coingecko_price`, `tg_bitmind_detect_image`), refreshed every 5 minutes. The repo ships `.agents/skills/telegraph/SKILL.md`. Use a burner key.

## Daemon feed (free)

(`raw/docs/using/daemon-signals.md`)

- `GET /daemon/api/questions` with `category`, `source`, `sort` (`recent|interest|affected|audience`), `order`, `since`, `until`, `since_hours`, `min_interest` (0 to 10), `limit` (1 to 100), `offset`.
- `GET /daemon/api/questions/top?since_hours=1&limit=10` (limit 1 to 50).
- `GET /daemon/api/categories`.
- Categories: POLITICS, ECONOMICS, GEOPOLITICS, TECHNOLOGY, CLIMATE, HEALTH, FINANCE, CRYPTO, SPORTS, SCIENCE, SOCIAL, AI, PHARMA, LAW, OTHER.
- CORS `*`, so a browser app can read it directly. `source=user` returns rows from direct Engine traffic.

## Things that will bite an app builder

1. A malformed x402 payment returns a bare `402`, identical to no payment. Use the library.
2. `payTo` must come from the challenge, never hardcoded.
3. `resource.url` and the escrow `Resource:` line omit the `/engine` prefix. Do not rebuild URLs from them.
4. `/v1/ask` without `/engine` is a 404.
5. Escrow balance is only as current as the last epoch settlement; WebSocket and ask charges are "committed" until then.
6. Many canonical intents have no miner. Check `miner_count` first.
7. There is no official Telegraph SDK other than the MCP server. Payments use the generic `@x402/*` packages or hand-rolled escrow signing; on-chain use is plain `cast`/viem against the Diamond. The OpenAPI specs are in `telegraphprotocol/Telegraph-api-docs` (`raw/docs/index.md`).
