# Scoring module (evaluator) spec

Everything here comes from `raw/docs/scoring/build-a-scoring-module.md` unless another file is named. Mirrored 2026-10-07. Nothing here has been tested against the live node yet; the things worth measuring first are listed at the end.

## What a scoring module is

A WASM binary, one per intent, that the node calls to score a miner's answer. It gets three strings (question, ground truth, miner answer) and returns one `f32` in [0, 1]. Each intent has exactly one active module, the "champion". If an intent has no registered champion, the node uses a built-in default scorer. The champion's scores feed the miner leaderboard, which drives routing (`raw/docs/miners/miner-overview.md`). So whoever holds the champion seat for an intent decides which miners get that intent's traffic.

## Sandbox

- Runs in-process in the node on **wazero** (Go WASM runtime).
- No network, no filesystem, no environment variables, no threads.
- No shared state: "Every call gets fresh memory", so no caching across calls.
- Only input is the three strings.
- Must be a single self-contained `.wasm` file, **32 MB or smaller**.
- Must be built for **`wasm32-unknown-unknown`**. A `wasm32-wasip1` build imports `fd_write`, `environ_get`, `environ_sizes_get`, `proc_exit` and fails at instantiation (`module[env] not instantiated`).
- The file must have **zero imports**. Check: `wasm-tools print my.wasm | grep -c '(import'` must print `0`.
- Languages named: Rust (recommended, used by the examples), C/C++ via Clang, TinyGo, AssemblyScript.

## The ABI

Three exports, exact names:

| Export | Signature (as in the Rust example) | Purpose |
|---|---|---|
| `alloc` | `extern "C" fn alloc(size: i32) -> i32` | Node asks for `size` bytes to write a string into; returns pointer. |
| `dealloc` | `extern "C" fn dealloc(ptr: i32, size: i32)` | Node says it is done with that memory. May be a no-op. |
| `rank_answer` | `extern "C" fn rank_answer(q_ptr: i32, q_len: i32, gt_ptr: i32, gt_len: i32, ma_ptr: i32, ma_len: i32) -> f32` | Score. |

- Arguments are always in that order: question, ground_truth, miner_answer. Each is a (pointer, byte length) pair of UTF-8 in your own memory, written there after your `alloc` returned the pointer.
- Return `0` for "not a match", `1` for "perfect".
- An empty or whitespace-only `miner_answer` must return exactly `0`.
- The docs call reading the arguments in the wrong order "the single most common bug".

The reference example (`telegraph-examples/wasm-scoring-module/rust-module`) is `#![no_std]`, a panic handler that calls `core::arch::wasm32::unreachable()`, a 1 MB static bump allocator (wraps the offset to 0 when full), and a scorer that returns `1.0` on exact string match, otherwise the fraction of the answer's words that appear in the ground truth (case-insensitive). `Cargo.toml` needs `[lib] crate-type = ["cdylib"]`.

```bash
rustup target add wasm32-unknown-unknown
cargo build --release --target wasm32-unknown-unknown
# -> target/wasm32-unknown-unknown/release/<your_module>.wasm
```

Things the docs do not say, that matter for a real module: whether `alloc` is called once per string or once for all three, the order of `alloc` calls, whether `dealloc` is ever called within one `rank_answer`, any time or fuel limit per call, and the stack size. The "fresh memory every call" sentence suggests a new instance per call, which means static state (like the bump allocator offset) starts from zero each time. Check with the go-tester.

## Testing locally

`telegraph-examples/wasm-scoring-module/go-tester` loads the module the same way the node does (via `alloc`, then `rank_answer`) and prints the score:

```bash
cd wasm-scoring-module/go-tester
go run . my_module.wasm \
  "What is the capital of France?" \
  "Paris is the capital of France." \
  "The capital of France is Paris."
```

Cases the docs tell you to try: exact answer (near 1), unrelated answer (near 0), empty string (exactly 0), a paraphrase of the right answer (should still score high), and several answers of different quality (better must score higher).

## Validation: what decides promotion

After registration the node downloads the binary, re-hashes it, and runs two stages. Fail either and the module is `rejected` with a recorded reason.

### Stage 1: structural

1. Loads in the sandbox and exports `rank_answer` (6 params), `alloc`, `dealloc`.
2. Empty or whitespace answer scores exactly `0`.
3. A correct answer scores **strictly** higher than an unrelated one for the same question. Failure text: `self-match (0.0000) did not beat unrelated cross-match (0.0000)`.
4. Survives very long answers ("tens of KB") and text "full of emoji and non-English characters" without crashing or trapping.

Note on point 4: the example's 1 MB bump allocator resets to offset 0 when it runs out, which would overwrite earlier strings. With three inputs of tens of KB this should fit in 1 MB, but a bigger heap or a real allocator is cheap insurance.

### Stage 2: beat the champion on the benchmark

The node has a fixed built-in benchmark: questions, each with one known-good answer and one known-bad answer. It scores your module and the current champion on it. You are promoted only if all of these hold:

| Check | Threshold as documented | Breakdown field |
|---|---|---|
| Self-match: `rank_answer(q, gt, gt)` for every benchmark question | **at least 0.75** on every question | `worst_self_match` |
| Scores vary across the benchmark | "above a small floor" (no number given) | `score_stddev` |
| Wins: questions where good > bad | **at least as many** as the champion | `candidate_wins` vs `champion_wins`, out of `comparable_cases` |
| Margin: mean(good score minus bad score) | **at least as large** as the champion's | `candidate_margin` vs `champion_margin` |
| Absolute margin floor | "clear an absolute margin floor" (no number given) | `candidate_margin` |
| Rank agreement with champion on real traffic | only run if "the intent has enough real traffic (several miners with scoring history)" | `historical_rows_evaluated` (0 if not run) |

The rank-agreement threshold is not stated in prose. It shows up only in an example rejection reason on the page: `"rank agreement below threshold (0.60), got: map[AGENT_TASK:0.11178552 ...]"`. So **0.60** is the observed threshold. Notice that the example module was registered for `CHAT_COMPLETION` but the agreement map is keyed by `AGENT_TASK` (and more, truncated). That suggests the historical check looks at real answers across several related intents, not only the registered one. That example also had `EvalScore: null`, so a module can be rejected on agreement before or without a benchmark score being stored.

The task brief I was given mentions a stdev floor of 0.05. **The docs do not give that number.** They only say "a small floor". The 0.05 that appears on the page is an example `champion_margin`, not a threshold. Treat 0.05 as unconfirmed until we see a rejection reason that quotes it.

Worked example from the docs: a promoted module had `candidate_margin` 0.37 against `champion_margin` 0.05, winning 32/32 benchmark questions against the champion's 19/32. So the benchmark had 32 comparable cases at that time.

### What this means for winning

- Ties win. "At least as many" wins and "at least as large" margin. You do not need to strictly beat the champion on the benchmark.
- On an intent with no champion you are compared with the built-in default scorer, "usually an easier margin to beat".
- The rank-agreement check pulls the other way: on an intent with real traffic, a module that ranks miners very differently from the incumbent is rejected even if it separates the benchmark better. A module that is much smarter than the champion could be penalised for disagreeing with it.
- The benchmark itself is not published. Read the `rejected` entries on `GET /engine/v1/intents/{INTENT}/wasm`: their `RejectionReason` strings are, in the docs' words, "a free list of the ways modules have already failed on that intent".
- The docs' own tips: reward semantic correctness, not word overlap with the question; exact match near 1; empty or nonsense near 0; consistent scores.

### Two descriptions of promotion

The protocol pages describe a different, slower path: challengers run in a 10% validator testing cohort, must meet a "Catch-Rate condition" (`δ_promote` 0.10), and become canonical after at least **3 test epochs** (`raw/docs/protocol/how-it-works.md`, `raw/docs/protocol/roles.md`, `raw/docs/protocol/addresses-and-params.md`). The scoring page describes benchmark promotion in minutes. Testnet has one validator, so a 10% cohort cannot exist there. I trust the scoring page for current behaviour.

## Registering

### Hash

**keccak256** of the exact bytes you host. Not SHA-256 (that is for miner YAMLs). The node re-downloads and re-hashes; a mismatch is a rejection you paid gas for. Hash what the URL actually serves:

```bash
export WASM_HASH=$(cast keccak "0x$(xxd -p -c 0 my_module.wasm)")
# the 0x prefix matters: without it cast hashes the hex text and gives a wrong hash silently
```

### Direct call

```solidity
registerWasm(bytes32 wasmHash, string wasmUrl, string intent, address feeAddress) returns (uint256 registrationId)
```

- `wasmUrl`: public `https://` or `ipfs://`, at most 32 MB.
- `intent`: one canonical intent string, exact. Otherwise reverts `unsupported intent`. Read the list with `getCanonicalIntents`.
- `feeAddress`: MACHINA payout, non-zero or reverts `zero fee address`. Can be a cold wallet.
- Gas only. No bond, no fee.

```bash
cast send "$DIAMOND" \
  "registerWasm(bytes32,string,string,address)(uint256)" \
  "$WASM_HASH" "$WASM_URL" "CHAT_COMPLETION" "$WASM_FEE_ADDRESS" \
  --rpc-url "$RPC" --private-key "$AUTHOR_PRIVATE_KEY"
```

The web path: host the `.wasm`, submit at `https://integrate.telegraphprotocol.com/`, which hashes and sends the transaction.

Emitted event:

```solidity
event WasmRegistered(uint256 indexed registrationId, address indexed author, bytes32 indexed intentId,
                     string intent, bytes32 wasmHash, string wasmUrl, address feeAddress);
```

`getWasm` returns **eight** values with `feeAddress` last. An ABI with seven silently drops the payout address. Modules registered before `feeAddress` existed read back `address(0)` and have no payout set; fix by deregistering and re-registering. (`raw/docs/troubleshooting.md`)

### Relayed (gasless) path, EIP-712

```solidity
registerWasmFor(address author, bytes32 wasmHash, string wasmUrl, string intent,
                address feeAddress, uint256 deadline, bytes signature)
```

Domain and type:

```ts
domain: { name: 'Telegraph', version: '1', chainId: 84532, verifyingContract: DIAMOND }
types: {
  RegisterWasm: [
    { name: 'author',     type: 'address' },
    { name: 'wasmHash',   type: 'bytes32' },
    { name: 'wasmUrl',    type: 'string'  },
    { name: 'intent',     type: 'string'  },
    { name: 'feeAddress', type: 'address' },
    { name: 'nonce',      type: 'uint256' },
    { name: 'deadline',   type: 'uint256' },
  ],
}
primaryType: 'RegisterWasm'
```

- `nonce` = `metaTxNonce(author)`, read right before signing. One counter covers `registerWasmFor`, `registerMinerFor`, `deregisterEntityFor`, `deregisterMinerFor`. It only advances on an accepted signature, so a reverted relay does not burn it. (`raw/docs/troubleshooting.md`)
- `deadline` in unix seconds.
- The signature covers every field, so a relayer cannot change binary, URL, intent or payout.
- `LibMetaTx: bad signature` causes, most common first: `verifyingContract` set to a facet instead of the Diamond; wrong `chainId`; stale nonce; a field changed after signing; replay. `LibMetaTx: signature expired` means past `deadline`. (`raw/docs/troubleshooting.md`)

The docs do not give the EIP-712 type for the relayed deregistration (`deregisterEntityFor`). Its arguments are `(author, registrationId, 2, deadline, signature)`; the type name and field order have to be found in the contract ABI or by trial.

### Duplicates

Same binary from the same address while it is registered and active: refused with `duplicate wasm hash`. A different address can register the same binary. After deregistering you can register the same binary again and get a new `registrationId`.

## Status

| Status | Meaning |
|---|---|
| `pending` | Fetched and being evaluated. "can last a few minutes". |
| `active` | Passed, and is now the champion. |
| `rejected` | Failed a check. Terminal. `RejectionReason` says which. |
| `superseded` | Was champion, a better module replaced it. |
| `deregistered` | Taken down by the author. Terminal. |

Endpoints (free, unauthenticated GETs on any node, base `https://devnode.telegraphprotocol.com`):

| Endpoint | Use |
|---|---|
| `GET /engine/validator/v1/wasm/{registrationId}` | One module. |
| `GET /engine/validator/v1/addresses/{address}/wasm` | Everything an address registered. |
| `GET /engine/v1/intents/{INTENT}/wasm` | All modules for an intent, including the `active` champion. |

Errors: `400` bad id, `404` no such id, `503` node has no WASM store.

Response fields: `RegistrationID`, `AuthorAddress`, `WasmURL`, `WasmHash`, `ActivationStatus`, `IntentID`, `RejectionReason`, `EvalScore` (your `candidate_margin`, null if never benchmarked), `EvalDetails` (JSON string of the breakdown fields), `EvalErrorCount` (evaluation errors like fetch failure or evaluator panic; at 3 the record is rejected with `gave up after N failed evaluation attempts`), `RegisteredAt`, `UpdatedAt`.

The champion's `EvalScore` is "roughly the `champion_margin` you have to match or beat".

## Deregistering and replacing

- `deregisterEntity(registrationId, 2)` from the registering address. `2` is the WASM entity type. Immediate, no epoch wait.
- Relayed: `deregisterEntityFor(author, registrationId, 2, deadline, signature)`.
- If you were champion, scoring falls back to the previous champion, or the default scorer if none.
- To upgrade, just register the new binary. If it wins, it takes over; deregistering the old one is optional.

## Rewards

- Script Authors get **20% of daily MACHINA emissions** "via Hash-Math, proportional to how often their script's hash is used as the Canonical across all active Intents" (`raw/docs/protocol/roles.md`, `raw/docs/protocol/tokenomics.md`). At genesis that pool is 1,440 MACHINA/day.
- Payout goes to `feeAddress`.
- That is all the docs say. There is no formula for "how often", no claim function, no epoch timing, and no statement that it is live on testnet. An author holding the champion seat on a busy intent would presumably earn more than one holding an empty intent, but the docs do not confirm whether "how often" means calls scored, intents held, or time held.
- Registering and deregistering cost gas only. There is nothing to lose except gas, and nothing to refund.

## What to measure on the live node before building

1. `GET /engine/v1/intents/{INTENT}/wasm` for each target intent: who is champion, their `EvalScore`, and every `RejectionReason`.
2. Whether any rejection reason quotes a stdev floor or a margin floor number.
3. Whether the rank-agreement check runs on our target intent (look for non-zero `historical_rows_evaluated` in `EvalDetails` of recent modules).
4. Per-call time or fuel limits, by testing a deliberately slow module.
5. Whether `feeAddress` on an active module has received any MACHINA (check the MACHINA token transfers to it).
