# Miner spec

Sources: `raw/docs/miners/miner-overview.md`, `raw/docs/miners/yaml-config.md`, `raw/docs/miners/validation-api.md`, `raw/docs/miners/miner-registration.md`, `raw/docs/troubleshooting.md`, mirrored 2026-10-07. Other files are named where used.

## What a miner actually is

A miner is an HTTP API plus a public YAML file that describes it. You do not run any Telegraph code. The Telegraph node calls your API on behalf of paying agents, using only what your YAML says. Bittensor subnets were the first miners, which is why `subnet` and `bittensor-` still show up in field names and slugs.

How a question reaches you:

1. An agent asks the Engine. The LLM router classifies the question into an intent and picks a miner and endpoint (`raw/docs/using/engine-ask.md`). Or the agent names your numeric `id` directly with `POST /engine/v1/ask/{id}`.
2. The node selects one of your endpoints by its `intents` list, then builds the HTTP request from the endpoint `description` and `params`. "It has your YAML and nothing else."
3. It injects your API key (stored on the node, never in the YAML), calls `base_url` + `external_path`, and returns your raw JSON to the agent as `result`.
4. For on-chain callers it maps `OnChainData` arrays into your request using `on_chain.request`, and maps your response back into `OnChainData` using `on_chain.fields` (`raw/docs/using/erc8183-jobs.md`, `raw/docs/using/onchain-miner-requests.md`).

So "serving answers" means keeping your upstream API up and making your YAML precise enough that an LLM request builder calls it correctly.

## The YAML

Start from `telegraph-examples/frontend/yaml/example-miner.yaml` (wraps a free, keyless weather API).

### Hard rules

- Required top level: `version` ("1"), `kind`, `id`, `slug`, `name`, `base_url`.
- **Every block is closed** (`additionalProperties: false` at root, inside `endpoints[]`, `auth`, `semantics.signal_mapping`). An unknown key fails with `Additional property <name> is not allowed`. No custom fields.
- `kind`: `miner` (on-demand), `validator` (polled data, needs `polling.interval_seconds`), `subnet` (Bittensor integration).
- `id`: numeric, must be unused across active miners, because requests are routed on it.
- `slug`: kebab-case `^[a-z0-9]+(-[a-z0-9]+)*$`. Your identity: only the wallet holding it can register it.
- `base_url`: must start with `http://` or `https://`.
- `input_schema` and `output_schema` are **top level only**. Putting them inside an endpoint is the most common rejection. They are documentation for callers, not enforced.
- At least one endpoint must declare `intents`. Every endpoint must have a `description`. `semantics.supported_intents` must be non-empty. Every intent an endpoint lists must also be in `supported_intents`. Every intent must be canonical (exact, case-sensitive) or `registerMiner` reverts with `MinerRegistryFacet: unsupported intent`.
- `semantics.signal_mapping` accepts only `confidence_field`, `label_field`, `reason_field`. No `type`.

### Endpoint fields (the complete list)

`path`, `external_path`, `method` (GET/POST/PUT/PATCH/DELETE), `description` (required), `intents` (required on at least one), `params` (recommended), `endpoint_base_url`, `content_type`, `multipart_fields`, `param_map`. The page says "Those ten fields are the whole list", though its own error table says "eight"; ten is what the table lists.

### `params`: the part that decides whether calls work

Grouped by location (`body`, `query`, `path`, `header`, `multipart`), each split into `required` and `optional`. Per parameter: `name` (upstream name, after `param_map`), `type` (`string|integer|number|boolean|array|object`), `intents` (which endpoint intents need it, or `["*"]`), `description`, optional `accepted_fields` (allowed values, each with `description` and `intents`).

The node does not validate ranges or formats. Put constraints in `description`: `"Latitude in decimal degrees, -90 to 90."`. Missing `params` is a warning, not a rejection, but the docs call guessed field names "the single most common cause of a miner rejecting the calls Telegraph sends it". One endpoint can serve several intents by giving `accepted_fields` values different `intents`.

### Auth and keys

- `auth.type`: `bearer` (header `Authorization`, prefix `Bearer `), `header` (set `header_name`), or `none`. Optional `value_prefix`.
- `auth.inject[]`: `in` (`header|query|body|multipart`), `name`, optional `secret` (pick from a JSON multi-secret key), `value_prefix`. If you declare both `auth.type` and an `inject` on the same header, the inject wins and the type's prefix is dropped (`raw/docs/troubleshooting.md`, flagged as `OVERWRITTEN` in `auth_applied`).
- `auth.env_var` is accepted and ignored. Nodes read no miner keys from the environment.
- The key is installed on the node after registration, bound to the wallet holding the slug. Unresolved top-level auth means the call goes out unauthenticated; an unresolved `inject` fails before the upstream call.

### Optional blocks

- `limitations[]`: `code`, `message`, `param`, `property` (`size_bytes|value|length|count|rate`), `value_bytes`, `value_num`, `operator`, `window_seconds`. Machine-enforced codes: `MAX_BODY_SIZE`, `MAX_PARAM_SIZE`, `MAX_PARAM_VALUE`, `MAX_PARAM_COUNT`. A `rate` limit is counted node-wide per miner and checked before the caller pays. Default backstop without a declared limit: **600 calls/minute** per miner (`MINER_DEFAULT_RATE_PER_MIN`).
- `errors`: `message_path`, `code_path`, `status_path`, `success_values` (default `["200"]`). If your API returns HTTP 200 for failures, set `status_path` so the caller is not charged and no signal is stored.
- `rate_limit_per_sec`, `cache_ttl_sec`, `circuit_threshold`, `circuit_cooldown_seconds`.
- `docs.{website,documentation,repository,twitter,discord}`.
- `on_chain`: `transform` (`direct` or `llm`, required inside the block), `min_price_usdc`, `fields.{strings,integers,bools}[]` (index, name, source_path, multiplier, transform_rule like `bool_from_eq:true`, or a description for `llm`), `prompt_template` (for `llm`; the docs say it uses GPT-4o), and `request[]` (endpoint keyword, method, `query_params` or `body`, each value `{source: strings.N|numbers.N|bools.N, optional, type: float|int, format: chat_messages}`). Without `on_chain.request` you cannot be targeted by on-chain miner requests.

Two full examples are in `raw/docs/miners/yaml-config.md` (Zeus weather, BitMind deepfake).

## Validate before paying gas

```
POST https://integrate.telegraphprotocol.com/api/validate
{"yaml": "<raw YAML text>", "api_key": "...", "miner_address": "0xYourWallet"}
```

No auth, no wallet, no gas. Use a JSON encoder for the body. `api_key` is required if your auth consumes one (else `400`). `miner_address` turns on identity pre-checks and lets the key be staged.

- Stage 1: schema plus canonical intents. Fails with `valid: false`, `errors`, no `results`.
- Stage 2: each endpoint called for real with your key, 30 s timeout. **`success: true` only means not 401, 403 or 5xx.** A 404 counts as a pass, so read `status`. Multipart endpoints are skipped and reported as passes.
- `warnings` carries "no `params`". `auth_applied` shows the exact credential sent, masked.
- `conflicts` (with `miner_address`): slug held by another wallet, or `id` used by another active miner.
- Key handling: stored if the slug is live (`api_key_stored`), staged against `miner_address` until registration lands (`api_key_staged`, `staged_until`), else dropped.
- Response `200` always means "ran"; check `valid`.

Operators can run the same check on their own node at `POST /miner-dispatcher/validate` with `X-Internal-Secret`.

## Register

1. Hash: **SHA-256** of the raw YAML bytes, `0x` prefixed. Hash what the URL serves (`curl -s <url> | sha256sum`); a trailing newline difference is a common mismatch.
2. Host on IPFS (recommended) or HTTPS. Must stay up; nodes re-fetch when rehydrating.
3. Call:

```bash
cast send "$DIAMOND" \
  "registerMiner(string,bytes32,address,uint256,string[])" \
  "$YAML_URL" "$YAML_HASH" "$FEE_ADDRESS" "$MIN_PRICE" \
  '["WEATHER_FORECAST","WEATHER_CHECK"]' \
  --rpc-url "$RPC" --private-key "$MINER_PRIVATE_KEY"
```

`MIN_PRICE` is 6-decimal USDC, minimum `10000` ($0.01). `feeAddress` must be non-zero.

Gasless: `registerMinerFor(miner, yamlUrl, yamlHash, feeAddress, minPriceUsdc, supportedIntents, deadline, signature)`, EIP-712 with domain `{name: "Telegraph", version: "1", chainId, verifyingContract: Diamond}`, nonce from `metaTxNonce`. The docs do not print the type struct for miners (they do for WASM). `deregisterMinerFor` is the relayed deregistration.

4. Event `MinerRegistered(registrationId indexed, miner indexed, yamlUrl, yamlHash, feeAddress, minPriceUsdc, supportedIntents)`. The per-registration `intentId` is not in the event; read field 5 of `getMiner(uint256)(address,string,bytes32,bool,bytes32,address,uint256,string[])`.

5. Activation is event-driven, usually under a minute. Check by `registrationId`, not slug:

```bash
curl -s https://devnode.telegraphprotocol.com/api/miners/<registrationId> | jq '.miner | {activation_status, rejection_reason, retrying}'
curl -s https://devnode.telegraphprotocol.com/miner-dispatcher/miners/address/<addr>/yamls
```

Statuses: `active`, `pending`, `unreachable` (retries about every 5 min, up to 5 times), `rejected` (terminal, fix and `updateMiner`), `superseded`, `deregistered`. A rejected registration releases its slug immediately.

The numeric `id` in `/api/miners` and the on-chain `registrationId` are different namespaces (`raw/docs/using/erc8183-jobs.md`).

6. Install the API key:

```bash
KEY_HASH=$(cast keccak "your-new-api-key")
curl -X POST "$NODE/miner-dispatcher/miners/$SLUG/api-key/challenge" -H "Content-Type: application/json" -d "{\"key_hash\":\"$KEY_HASH\"}"
# personal_sign the returned "message" verbatim with the registering wallet
curl -X POST "$NODE/miner-dispatcher/miners/$SLUG/api-key" -H "Content-Type: application/json" -d '{"nonce":"...","signature":"0x...","api_key":"your-new-api-key"}'
```

Challenge single-use, expires in 5 minutes. The node sandbox-tests the key before storing. `200` stored, `401` bad signature or challenge, `422` your endpoints rejected the key, `429` key changed in the last 30 s.

### Update and leave

- `updateMiner(uint256 oldRegistrationId, string, bytes32, address, uint256, string[])` atomically deregisters and re-registers. New `registrationId`, new `intentId`, same key (same wallet). If the new YAML is rejected, the old registration keeps serving.
- `deregisterMiner(uint256)`. Gas only, no unbonding.

## How miners are scored

- Each intent's champion scoring module scores your answer against ground truth (see `research/evaluator-spec.md`). Validators reach a stake-weighted median per answer, called the Canonical Score (`raw/docs/protocol/how-it-works.md`). On testnet there is one validator, so this is one node's score.
- Leaderboard position comes from the Canonical Score over "the most recent epoch tournament and ongoing spot checks".
- Routing at genesis: rank 1 gets 70%, rank 2 gets 20%, rank 3 gets 10%. The docs do not say what rank 4 and below get; read literally, nothing outside the 5% grace pool. No cap on miners per intent.
- First 7 days: grace period. Not on the leaderboard. All grace-period miners share 5% of routed traffic equally.
- Spot checks about every 20 s. A drop of more than 20% below your leaderboard score removes you from routing until the next epoch re-scores you.
- Tier A intents are exact-match scored, Tier B by LLM context plus WASM (`raw/docs/using/intents.md`).

## How miners are paid

- Price per call: `min_price_usdc x demand_multiplier` (1.0x to 10.0x by 24 h intent volume, table in `research/protocol.md`).
- "Earnings = min_price_usdc x demand_multiplier x 0.98 -> MACHINA at market price."
- Paid in MACHINA to `feeAddress`, never USDC. 2% goes to the Treasury.
- For x402, escrow and WebSocket traffic, the docs describe a TWAP settler: 24 h of 0.01 USDC drips into Uniswap V3 with ±30 s jitter, only once 100 USDC has accumulated (`raw/docs/protocol/tokenomics.md`).
- For ERC-8183 jobs the miner is paid at `jobBasePrice` (1 USDC on testnet), not its floor, and the 98% is swapped and sent in the same transaction that resolves the job (`raw/docs/using/erc8183-jobs.md`).
- On-chain miner requests pay the miner nothing; the caller pays gas only (`raw/docs/using/onchain-miner-requests.md`).
- Miners get no emissions.
- Worked example from the docs: $0.01 floor, intent at 5,000 requests/day (1.5x), 500 of those routed to you: about $7.50/day of MACHINA.

## Opportunities and traps the docs point at

- 63 intents added on 2026-09-08 had no live miner (`raw/docs/using/intents.md`). A miner on one of those has no competition. Check `miner_count` on `GET /engine/v1/intents`.
- An intent may be canonical but routed to nobody; the docs say an empty classification can return an empty result (`raw/docs/troubleshooting.md`).
- Rate limits are node-wide per miner, so a free-tier upstream can be exhausted by other callers.
- An API that returns errors inside HTTP 200 will be paid for and stored as a signal unless you declare `errors.status_path`.
