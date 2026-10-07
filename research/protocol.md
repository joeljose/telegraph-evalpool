# How Telegraph works, end to end

Source: the Telegraph docs, mirrored on 2026-10-07 into `raw/docs/` (see `raw/docs/INDEX.md`). Every claim below is what the docs say, with the file it came from. I have not yet checked any of it against the live node or chain. Where pages disagree with each other I say so.

## The one-paragraph version

Somebody (an "agent") wants an answer: a weather forecast, a crypto price, a chat completion. They pay in USDC. A Telegraph node classifies the question into an **intent**, picks a **miner** that serves that intent, calls the miner's HTTP API, and hands back the answer with a `signal_hash`. Miners are paid in MACHINA, bought on Uniswap with 98% of the USDC the agent paid. The other 2% goes to the Treasury. Separately, **validators** score miner answers with a WASM **scoring module** per intent, and those scores decide which miners get traffic. Validators and scoring-module authors are paid out of MACHINA emissions, not out of agent payments. (`raw/docs/introduction.md`, `raw/docs/protocol/tokenomics.md`)

## The chain and contracts

Everything on testnet runs on **Base Sepolia, chain ID 84532**. Mainnet is planned for Base. (`raw/docs/protocol/addresses-and-params.md`)

| Thing | Address / value |
|---|---|
| Diamond (Port), the one contract you call | `0x5a2324aA18613FAD4e44bDF0d6c73Ec1f6D87ff8` |
| MACHINA token | `0x7b9Bd0e5f9a4D0A01db18823De1D8442C84993b7` |
| USDC (Circle, Base Sepolia) | `0x036CbD53842c5426634e7929541eC2318f3dCF7e` |
| Treasury | `0xffe89e1f0a77C600Ad938b57180E5be3e3119f40` |
| x402 receiver (EVM) | the Diamond itself |
| x402 receiver (Solana) | `G53EbeTZSNsAn7bj6iMFUQnq3zpDdEbHhKkPRywo8bix` |
| Live node | `https://devnode.telegraphprotocol.com` (Engine at `/engine`, Daemon at `/daemon`, same process) |
| WebSocket | `wss://devnode.telegraphprotocol.com/engine/ws` |
| x402 facilitator | `https://facilitator.payai.network` |

The Diamond is an EIP-2535 style proxy with facets. Facet names that show up in the docs: `EscrowFacet`, `JobFacet`, `MinerRegistryFacet`, `IntentRegistryFacet`, `SignerFacet`. You always call the Diamond address, never a facet (this matters for EIP-712 signatures, see `raw/docs/troubleshooting.md`). The docs say the Diamond is the source of truth if the address table drifts:

```bash
cast call $DIAMOND "usdcToken()(address)"    --rpc-url $RPC
cast call $DIAMOND "machinaToken()(address)" --rpc-url $RPC
cast call $DIAMOND "getTreasury()(address)"  --rpc-url $RPC
cast call $DIAMOND "getCanonicalIntents()(string[])" --rpc-url $RPC
cast call $DIAMOND "getJobBasePrice()(uint256)" --rpc-url $RPC
```

**Testnet is a single validator.** One genesis node signs blocks, submits epochs and resolves jobs. BFT consensus (43 of 64) "is not operational on testnet". (`raw/docs/validators/validator-overview.md`, `raw/docs/validators/validator-setup.md`, `raw/docs/validators/key-management.md`). So most of the validator machinery below (zkTLS, commit-reveal, stake-weighted median, slashing) is design, not something running today. Routing, x402, escrow, jobs, the Daemon and scoring-module registration are described as working.

The node itself is a private Go repo (`telegraphprotocol/Telegraph`, "request access"). The public repos are `Telegraph-MCP`, `Telegraph-api-docs` and `telegraph-examples`. (`raw/docs/index.md`, `raw/docs/validators/validator-setup.md`)

## Intents

An intent is an uppercase label for a kind of task: `WEATHER_FORECAST`, `CHAT_COMPLETION`, `DEEPFAKE_DETECTION`. The canonical set lives on-chain. The docs say there were **108** canonical intents as of 2026-09-08, of which 63 were added that day and "None of them has a live miner yet". (`raw/docs/using/intents.md`)

Each intent is scored in one of three tiers (`raw/docs/using/intents.md`):

- **Tier A, deterministic:** "WASM exact match". One right answer. Prices, weather, gas, CVE lookups, media authenticity.
- **Tier B, LLM-judge:** "A language model supplies context and the WASM module scores quality against it." Chat, search, sentiment, translation.
- **A/B hybrid:** a comparator for the checkable part plus an LLM judge for the rest.

Two different "intent IDs" exist, which is confusing:

- `keccak256("CHAT_COMPLETION")`: the hash of the name. Used by `createJob` to let the protocol pick a miner. (`raw/docs/using/erc8183-jobs.md`)
- A per-registration `intentId = keccak256(miner ‖ yamlHash ‖ registrationBlock)`, returned as field 5 of `getMiner`. Used to pin a job to one miner. Changes on every `updateMiner`. (`raw/docs/miners/miner-registration.md`, `raw/docs/protocol/how-it-works.md`)

Free discovery: `GET /engine/v1/intents` (each intent with description and `miner_count`), `GET /engine/v1/intents/{INTENT}/miners`, `GET /api/miners`. (`raw/docs/using/inference-paths.md`)

## Miners

A miner is any HTTP API described by a YAML file. You do not run Telegraph software as a miner. You host your API, write a YAML that tells the node how to call it, pin the YAML (IPFS recommended), and call `registerMiner` on the Diamond with the SHA-256 of the YAML bytes. No bond, gas only. Nodes pick up the `MinerRegistered` event, fetch the YAML, check the hash and schema, and activate the miner, "usually within a minute". (`raw/docs/miners/miner-registration.md`)

For each routed question the node "has to turn a natural-language task into an HTTP request against your API. It has your YAML and nothing else", using the endpoint `description`, `intents` and `params`. (`raw/docs/miners/yaml-config.md`). Details in `research/miner-spec.md`.

### Routing

- Leaderboard per intent, built from validator scores. At genesis the top three miners get **70% / 20% / 10%** of routed requests. Governance can change these. (`raw/docs/miners/miner-overview.md`, `raw/docs/protocol/addresses-and-params.md`)
- New miners spend **7 days** in a grace period. All grace-period miners together share **5%** of routed traffic equally. After that their grace-period score sets their starting leaderboard position. (same files)
- **Spot checks** every ~20 seconds, triggered by the latest Base block hash plus the intent ID. If a miner's spot-check score drops **more than 20%** below its last leaderboard score, it gets a Routing Revocation and loses traffic until the next epoch tournament re-scores it. (`raw/docs/protocol/how-it-works.md`, `raw/docs/miners/miner-overview.md`)
- The auto-routed Engine call is classified by an "LLM router" and has a fallback miner lined up behind the primary. (`raw/docs/using/engine-ask.md`)

How the 70/20/10 split, the 5% grace pool and the LLM router's choice combine is not explained anywhere. The Engine response's `reasoning` field ("Weather forecast query, routed to Zeus...") reads like the router picks by capability, not by leaderboard weight. I would treat the 70/20/10 numbers as the stated design and measure what actually happens.

## Validators and scoring

The validation pipeline as designed (`raw/docs/protocol/how-it-works.md`, `raw/docs/validators/validator-overview.md`):

1. **Ground truth via zkTLS.** An elected Leader scrapes the intent's canonical data source from a whitelisted URL and produces a zkTLS proof. Other validators check the proof without calling the API themselves.
2. **WASM scoring.** Every validator runs the intent's scoring module on (question, ground truth, miner answer) and gets a Local Score in [0, 1].
3. **Commit-reveal.** Validators broadcast hash(score + nonce), then reveal after 45 s (commit timeout 45 s, reveal timeout 45 s, leader failover 90 s).
4. **Consensus.** The Leader takes the **stake-weighted median** as the Canonical Score. Needs **43 of 64** validators. After 3 failed rounds it drops to **33 of 64** and flags receipts `Reduced_Consensus`.
5. **Settlement.** Once per epoch (24 h) the Block Builder submits one transaction to the Diamond: an Epoch State Root (Merkle root of scores, leaderboard updates, rewards) plus a BLS aggregate signature.

### Validator economics (`raw/docs/validators/validator-overview.md`, `raw/docs/protocol/addresses-and-params.md`)

- Active set: top **64** by total stake (own plus delegated). Minimum bond **100 MACHINA**. Unbonding **21 days**.
- Pay: **60%** of daily emissions, split equally. At genesis 7,200 x 0.6 / 64 = ~67.5 MACHINA per validator per day. Plus gas reimbursement from the Treasury.
- Testing cohort: **10%** of validators each epoch also run a challenger scoring script. They split an Internal Audit Fee of **2%** of the epoch validator pool.
- Penalties:
  - A (liveness): offline 7 days straight, or missed >50% of rounds in a rolling 7 days. Lose emissions, ejected, 21-day unbond. No slash.
  - B (fabricating ground truth): **20%** of stake slashed to Treasury, permanent ban of both keys.
  - C (deviation): Local Score more than **0.15** from the Canonical Score. Lose that round's emissions, one strike. 5 strikes in 30 days means ejection.
  - Front-running: 7-epoch emission forfeiture plus liveness ejection.
- Two keys: cold Manager key (stake, claims, rotation) and hot Operator key (consensus signing). `rotateOperatorKey(newOperatorKey)`. Signer registration is `addSigner(...)` on the Diamond. (`raw/docs/validators/key-management.md`, `raw/docs/validators/validator-setup.md`)
- Delegators stake to a validator and pull their share (after commission) from the Port Contract. (`raw/docs/protocol/roles.md`)

### Scoring modules ("Script Authors")

Anyone can register a WASM scoring module for an intent with `registerWasm(bytes32 wasmHash, string wasmUrl, string intent, address feeAddress)`. Gas only. Each intent has one active "champion"; a new module must pass structural checks and then match or beat the champion on a built-in benchmark. Script Authors are paid **20%** of daily emissions "via Hash-Math", proportional to how often their script is the canonical one across intents. Full detail in `research/evaluator-spec.md`. (`raw/docs/scoring/build-a-scoring-module.md`, `raw/docs/protocol/roles.md`)

**The docs describe two different promotion mechanisms.** The protocol pages say challengers run in a 10% testing cohort and become canonical by a "Catch-Rate condition" (δ_promote 0.10) after at least 3 test epochs (`raw/docs/protocol/how-it-works.md`, `raw/docs/protocol/roles.md`, `raw/docs/protocol/addresses-and-params.md`). The scoring-module page says a node runs a benchmark head to head against the champion and promotes or rejects within minutes, with statuses `pending`/`active`/`rejected`/`superseded`/`deregistered` and live status endpoints (`raw/docs/scoring/build-a-scoring-module.md`). I trust the scoring-module page for how things work today: it is more specific, it shows real API output dated 2026-08-15, and its troubleshooting entries (`raw/docs/troubleshooting.md`) match it. The cohort / catch-rate flow reads like the mainnet design.

## Payments: how USDC moves

### What an agent pays

- Per call price = miner floor `min_price_usdc` x demand multiplier. Minimum floor **0.01 USDC** (`10000` in 6-decimal units). The floor is set at registration and changed only via `updateMiner`. (`raw/docs/protocol/tokenomics.md`, `raw/docs/miners/miner-overview.md`)
- Demand multiplier by rolling 24 h request volume for the intent:

| 24h volume | Multiplier |
|---|---|
| 0 to 999 | 1.0x |
| 1,000 to 9,999 | 1.5x |
| 10,000 to 99,999 | 2.5x |
| 100,000 to 999,999 | 5.0x |
| 1,000,000+ | 10.0x |

- ERC-8183 jobs ignore the miner floor and use a protocol-wide `jobBasePrice`, **1 USDC** (`1000000`) on testnet, scaled by the same multiplier. (`raw/docs/using/erc8183-jobs.md`)
- WebSocket `ask`/`ask_direct`: flat **$0.01** per call from escrow, no multiplier. (`raw/docs/using/websocket-signals.md`)
- On-chain miner requests: **gas only**, no USDC. (`raw/docs/using/onchain-miner-requests.md`)
- Daemon feed reads: free. (`raw/docs/using/daemon-signals.md`)
- Failed calls are not charged on any rail. (`raw/docs/using/x402-inference.md`, `raw/docs/using/escrow-inference.md`)

The six rails are compared in `research/apps-spec.md`.

### Where it goes

- **2% (200 bps) protocol fee** to the Treasury on x402, Engine and ERC-8183 payments. (`raw/docs/protocol/tokenomics.md`)
- **98%** to the miner, as MACHINA. The tokenomics page says it goes into a TWAP Settler that drips it into a Uniswap V3 pool over 24 h in **0.01 USDC** chunks with **±30 s** jitter, and only runs once **100 USDC** has accumulated (otherwise it rolls to the next epoch). Payout lands at the miner's fee address. (`raw/docs/protocol/tokenomics.md`, `raw/docs/miners/miner-overview.md`)
- **Exception, jobs:** an ERC-8183 job swaps the miner's 98% "through the DEX" inside the same `transitionToTerminal` transaction and sends MACHINA to the miner right away (`980000` USDC worth for a 1 USDC job, `20000` fee). No TWAP, no 100 USDC minimum. (`raw/docs/using/erc8183-jobs.md`)
- x402 `exact` payments settle on-chain per call through the facilitator (which may batch several payments into one tx). Escrow and WebSocket charges are queued and settled once per epoch in `submitEpoch`. "Both rails converge on exactly the same aggregator, the same merkle root and the same claim path." (`raw/docs/using/x402-inference.md`, `raw/docs/using/escrow-inference.md`)
- On testnet the node logs "No USDC accumulated, skipping submit" when there is no traffic. (`raw/docs/validators/validator-setup.md`)

### Escrow

USDC deposited on the Diamond via `approve` then `depositUSDC(amount)`. One balance funds HTTP escrow calls, WebSocket, and ERC-8183 jobs. Withdrawals go `requestWithdraw` then `executeWithdraw` after a **4 hour** timelock. A pending withdrawal blocks `outboundSubnetMessage`. Shortfalls at settlement become on-chain `agentDebt` and suspend delivery until paid. (`raw/docs/using/escrow-inference.md`, `raw/docs/using/websocket-signals.md`, `raw/docs/using/onchain-miner-requests.md`)

## MACHINA and emissions

(`raw/docs/protocol/tokenomics.md`, `raw/docs/protocol/addresses-and-params.md`)

- Max supply **21,000,000**. No pre-mine, no team or VC allocation.
- Genesis emission **7,200 MACHINA/day**. `E(t) = 7200 x 2^(-floor(t/1461))`, t = epoch number, epoch = 24 h, so halving every 1,461 epochs (4 years).
- Split: **60%** validators, **20%** script authors, **20%** Treasury. **Miners get 0% of emissions.**
- The page claims "~11.6M MACHINA (as of testnet)" circulating. At 7,200/day that would take about 4.4 years of emissions, so this number cannot come from the stated schedule alone. Treat it as unexplained.

## Governance

Activates once there are 43 validators. One validator, one vote. Proposals need 43/64. Timelock 14 days, or 30 days for validator cap, epoch length and BFT threshold. Emergency veto 54/64, with a 90-day resubmission block. Immutable: max supply, halving schedule, the 60/20/20 split, zero pre-mine. (`raw/docs/protocol/addresses-and-params.md`)

## Bonds and fees, all in one place

| Who | Bond | Fee to join | Ongoing |
|---|---|---|---|
| Agent | none | none | pays per call; 2% of it is protocol fee |
| Miner | none | gas | receives 98% of payment as MACHINA |
| Scoring module author | none | gas | 20% emission pool, by Hash-Math |
| Validator | min 100 MACHINA, top 64 by stake | gas | 60% emission pool; 20% slash for fabrication |
| Delegator | any amount | gas | share of validator emissions after commission; 21-day unbond |

Sources: `raw/docs/protocol/addresses-and-params.md`, `raw/docs/protocol/roles.md`, `raw/docs/scoring/build-a-scoring-module.md`.

## The Daemon

A background loop in the node that produces signals nobody asked for. Each cycle it runs **Collectors** (YAML scrapers registered on-chain via `IntentRegistryFacet`; sources named include Polymarket, GDELT, Reddit, Hacker News, Open-Meteo, clinical trials), turns the data into questions with a category and interest score, answers them through the Engine as internal traffic, stores them in Postgres, serves them at `/daemon/api/questions`, and pushes them to WebSocket subscribers. These are what the Intelligence Terminal (`https://alexandria.telegraphprotocol.com/`) shows. (`raw/docs/using/daemon-signals.md`, `raw/docs/protocol/how-it-works.md`)

Cycle length disagrees: "every 3 hours in production" in `raw/docs/protocol/how-it-works.md`, `raw/docs/using/daemon-signals.md`, `raw/docs/using/websocket-signals.md` and `raw/docs/validators/validator-setup.md`, but "default 30 minutes in production" in `raw/docs/troubleshooting.md`. Four pages to one, so I go with 3 hours, but it is a config value (`DAEMON_CYCLE_INTERVAL`) and the live node could use either.

## Contradictions and gaps found in the docs

1. Scoring-module promotion: testing-cohort catch-rate over 3 epochs vs. immediate benchmark against the champion (see above).
2. Miner payout timing: 24 h TWAP with 100 USDC minimum (`tokenomics.md`) vs. immediate swap for jobs (`erc8183-jobs.md`).
3. Daemon cycle: 3 h vs 30 min.
4. Payment header name: x402 `exact` uses `PAYMENT-SIGNATURE` (`x402-inference.md`, `mcp-server.md`); escrow uses `X-PAYMENT`, and `escrow-inference.md` calls it "the same `X-PAYMENT` header" while also saying "Send it in `X-PAYMENT`, not `PAYMENT-SIGNATURE`". Escrow receipts come back in `X-PAYMENT-RESPONSE`, x402 receipts in `X-TELEGRAPH-RECEIPT`.
5. YAML endpoint field count: "Those ten fields are the whole list" vs. "a key outside the eight listed above" in the same page's error table (`yaml-config.md`).
6. "agents can't pay less" than the miner floor (`miner-overview.md`) vs. WebSocket ask at a flat $0.01 regardless of floor (`websocket-signals.md`).
7. The Script Author 20% emission payout ("Hash-Math") is never explained further: no formula, no claim function, no schedule. With one validator on testnet and no epoch-reward description for authors, it is unclear whether authors are paid anything today.
8. How the scoring module gets its `ground_truth` for Tier B intents is not stated. zkTLS scraping fits Tier A (prices, weather). For chat it is presumably an LLM answer, but the docs only say "A language model supplies context".
9. Circulating supply of ~11.6M is inconsistent with the emission schedule.
10. Three dead doc links: `/docs/getting-started/core-concepts`, `/docs/node-overview/whats-in-a-node`, `/docs/setup/local-setup` (`raw/docs/INDEX.md`).
