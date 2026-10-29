#!/usr/bin/env bash
# Build, test and gate the CRYPTO_TRANSFER_VERIFY module. Runs inside the
# toolchain container, from the repo root:
#
#   toolchain/run scoring/crypto-transfer/check.sh          # bench sets, gauntlet, tsc gates
#   toolchain/run scoring/crypto-transfer/check.sh --quick  # skip the tsc gates runs
#
# The default scorer is never run here. Its scores on every bench row are saved
# in bench/sources/crypto_transfer_baseline_scores_2026-10-27.json (same module,
# rowscore, one instance), and its scores on the real miner answers are in
# dev-fixtures/traffic.json. tsc and rowscore are built into /cache/bin when missing.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
intent=CRYPTO_TRANSFER_VERIFY
export CARGO_TARGET_DIR=/cache/target-crypto GOCACHE=/cache/gocache GOPATH=/cache/gopath
wasm=/cache/wasm/crypto-transfer.wasm
saved="$repo/bench/sources/crypto_transfer_baseline_scores_2026-10-27.json"
out=/cache/scores/crypto
quick=0
[ "${1:-}" = "--quick" ] && quick=1
cd "$here"

echo "== unit tests"
cargo test --release -q 2>&1 | grep -E "test result|panicked|error" || true
cargo test --release -q >/dev/null

echo "== build"
cargo build --release -q --target wasm32-unknown-unknown
mkdir -p /cache/wasm /cache/bin "$out"
cp "$CARGO_TARGET_DIR/wasm32-unknown-unknown/release/crypto_transfer.wasm" "$wasm"
echo "$(stat -c %s "$wasm") bytes"

wat="$(wasm-tools print "$wasm")"
imports=$(grep -c '(import' <<<"$wat" || true)
echo "imports: $imports"
[ "$imports" = 0 ] || { echo "FAIL: module has imports"; exit 1; }
for e in memory alloc dealloc rank_answer; do
  grep -q "(export \"$e\"" <<<"$wat" || { echo "FAIL: missing export $e"; exit 1; }
done
echo "exports: memory alloc dealloc rank_answer"

[ -x /cache/bin/tsc ] || (cd "$repo/tools/gate/tsc" && go build -o /cache/bin/tsc .)
# Built per module: this copy also reads adversarial "cases" files.
(cd "$here/tools/rowscore" && GOFLAGS=-mod=mod go build -o /cache/bin/rowscore-crypto .)
rowscore=/cache/bin/rowscore-crypto

for name in fixtures heldout; do
  f="$repo/bench/$name/$intent.json"
  echo "== $name: $f"
  "$rowscore" "$wasm" "$f" > "$out/ours-$name.txt"
  python3 tools/stats.py saved "$saved" "$name" "$f" > "$out/default-$name.txt"
  python3 tools/stats.py fixtures "$out/ours-$name.txt" "$out/default-$name.txt"
  echo "fixture rows only: $(python3 tools/stats.py traffic "$out/ours-$name.txt" "$out/default-$name.txt")"
done

traffic="$here/dev-fixtures/traffic.json"
echo "== rank agreement on real miner answers ($traffic)"
"$rowscore" "$wasm" "$traffic" > "$out/ours-traffic.txt"
python3 tools/stats.py saved - traffic "$traffic" > "$out/default-traffic.txt"
python3 tools/stats.py traffic "$out/ours-traffic.txt" "$out/default-traffic.txt"

adv="$repo/bench/adversarial/$intent.json"
fix="$repo/bench/fixtures/$intent.json"
echo "== bench adversarial"
"$rowscore" "$wasm" "$adv" > "$out/ours-adv.txt"
python3 tools/stats.py adv "$out/ours-adv.txt" "$adv" "$out/ours-fixtures.txt" "$fix"
python3 tools/stats.py saved "$saved" adversarial "$adv" > "$out/default-adv.txt"
echo "default: $(python3 tools/stats.py adv "$out/default-adv.txt" "$adv" "$out/default-fixtures.txt" "$fix" | tail -1)"

echo "== tsc gauntlet"
/cache/bin/tsc gauntlet "$wasm" --intent "$intent" --fixtures "$fix" || true

[ "$quick" = 1 ] && exit 0
for name in fixtures heldout; do
  f="$repo/bench/$name/$intent.json"
  echo "== tsc gates, $name, champion = default scorer's saved margin and wins"
  read -r -a champ <<<"$(python3 tools/stats.py champ "$out/default-$name.txt")"
  /cache/bin/tsc gates "$wasm" --intent "$intent" --fixtures "$f" "${champ[@]}" || true
done
