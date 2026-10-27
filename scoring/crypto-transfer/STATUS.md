# CRYPTO_TRANSFER_VERIFY module: status at pause (2026-10-27)

Paused on request. Nothing has been scored with our module yet.

## Done

- Read the template (`scoring/corp-registry/`: README, RESULTS, check.sh, src, tools), `research/crypto-transfer-traffic.md`, the CRYPTO_TRANSFER_VERIFY section of `bench/README.md`, the fixture and adversarial sets, and the tsc gauntlet attack code (`tools/gate/tsc/internal/attacks/`). The held-out set was not opened.
- Crate scaffolded: `Cargo.toml` (package `crypto-transfer`), `src/lib.rs` (host ABI, copied from the template unchanged except the header line), `tools/rowscore` and `tools/stats.py` (copied unchanged).
- `src/score.rs` is a **placeholder**: blank answer 0, exact copy 1.0, everything else 0. It exists only so the crate builds. Checked in the toolchain container with `CARGO_TARGET_DIR=/cache/target-crypto`: `cargo test` passes and the wasm32 build gives a 5,999 byte `crypto_transfer.wasm`.

## Measured so far

No default-scorer run was needed and none was started. Its scores are already in `bench/sources/crypto_transfer_baseline_scores_2026-10-27.json` (fixtures and held-out as [self, good, bad] per case, adversarial one per entry), computed with rowscore and one reused instance:

| Set | Worst self | Margin | Wins | Spread |
|---|---|---|---|---|
| fixtures (40) | 0.756 | 0.033 | 25/40 | 0.132 |
| held-out (20) | 0.756 | 0.011 | 9/20 | 0.125 |
| adversarial (37) | | | 0/37 under ceiling, 14 above the good answer | |

So the tsc gates flags are `--champion-margin 0.033 --champion-wins 25` on fixtures and `--champion-margin 0.011 --champion-wins 9` on held-out. Compute the exact values from the JSON file. Do not round.

Default scores on real miner answers (5 cases, 22 rows) are in the table in `research/crypto-transfer-traffic.md`, section "The default scorer on real answers", to 3 decimals. The answers themselves are in `raw/api/crypto_transfer_miner_probes_2026-10-27.json`. These rows are the Spearman stand-in for this intent, because it has no live traffic.

## Design decided, not yet written

Same shape as corp-registry: `score = 0.99 * (0.4 * lex + 0.6 * fact) * penalties`, with the same lexical base (cosine, bm25, length sigmoid). Reuse from the template: Doc tokenizer, same_text, cosine, bm25, flips_a_claim, echoes, the injection, non-answer, homoglyph, repeat and padding checks.

Facts to extract:

- **Status bits**: SUCCESS, FAILED, PENDING, NOTFOUND, MINED, plus negated forms. Negation means not, no, never, cannot or "didn t" within 4 tokens before the word, stopping at punctuation and inheriting through "or". "status 1" and "status 0" count, "status": "ok" counts as success, "failure" counts as failed, "unconfirmed" counts as not mined. The truth's bits are expanded into everything they imply (success implies mined, not failed, not pending, not not-found, and so on). Any answer bit outside that set costs about x0.25.
- **Addresses** (0x plus 40 hex, case folded): the role comes from the label up to 3 tokens back (from, sender, by, to, recipient, contract, token), with "to (contract)" counting as to, a "not" before the label cancelling it, and "X sent ... to" or "X -> Y" for addresses with no label. Penalties: from and to swapped, a from or to that is not in the truth, and the token contract given as the recipient (token-blind) when the real recipient is missing.
- **Hash** (0x plus 64 hex): no credit, because the question gives it. A foreign hash with the truth's hash absent, or a hash within a few characters of the truth's, costs about x0.2.
- **Numbers**: commas are thousands separators only when exactly 3 digits follow, otherwise a decimal comma. Keep a number if it has a fraction or is 100 or more, and drop zero. The unit comes from the next token or the 2 tokens before it (wei, raw and gwei, or eth, pol, usdc and usdt with their decimals), and the number is converted to base units. A match is equal base value, equal raw value, or truth rounded to the answer's precision. Same digits but a different scale is a decimal slip and costs about x0.3. One or two digits off a number of 5 or more digits costs about x0.5.
- **Token symbols** (eth, weth, usdc, usdt, eurc, dai, pol and matic, with sepoliaeth counted as eth): a symbol the truth does not name costs about x0.35.
- **Chains**: a chain the truth negates ("Not on Base") but the answer asserts costs about x0.4. "base" followed by "fee" is not a chain.
- **No anchor** (no truth address or truth number in the answer, when the truth has addresses) costs about x0.3. This catches template mimicry and hash echo.
- Facts given in the question are dropped from precision and recall, as in the template.

## Left to do

1. Write `src/score.rs` per the design above, with unit tests (blank 0, copy 1.0, near misses, attacks).
2. Write `check.sh` (adapt the template's: `CARGO_TARGET_DIR=/cache/target-crypto`, wasm `/cache/wasm/crypto-transfer.wasm`). Read the default scores from the bench/sources JSON instead of running baseline.wasm. Note that `stats.py adv` expects `entries` and `case`, but this adversarial file uses `cases` and `base_case`. rowscore would also read that file as a fixture set (good_answer and bad_answer are empty), so both need a small fix for the adversarial file.
3. Build `dev-fixtures/traffic.json` from the probe answers plus the research-table default scores, for Spearman.
4. Tune on bench fixtures and adversarial only. Then run once on held-out, the adversarial list, `tsc gauntlet`, and `tsc gates` with the champion flags above.
5. Write README.md and RESULTS.md in the template's form.

## Resume

```bash
cd /home/joel/Projects/telegraph_hackathon/scoring/crypto-transfer
../../toolchain/run bash -c 'CARGO_TARGET_DIR=/cache/target-crypto cargo test --release && CARGO_TARGET_DIR=/cache/target-crypto cargo build --release --target wasm32-unknown-unknown'
```

Then start at step 1 above.
