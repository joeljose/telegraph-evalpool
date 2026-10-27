#!/usr/bin/env bash
# Build, test and gate the CORPORATE_REGISTRY_LOOKUP module. Runs inside the
# toolchain container, from the repo root:
#
#   toolchain/run scoring/corp-registry/check.sh          # dev fixtures + bench sets
#   toolchain/run scoring/corp-registry/check.sh --quick  # skip the tsc gates runs
#   toolchain/run scoring/corp-registry/check.sh --full   # tsc gates with the live default scorer (hours)
#
# Needs /cache/wasm/baseline.wasm (the default scorer, see tools/gate/README.md).
# tsc and rowscore are built into /cache/bin when missing.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
intent=CORPORATE_REGISTRY_LOOKUP
export CARGO_TARGET_DIR=/cache/target-corp GOCACHE=/cache/gocache GOPATH=/cache/gopath
wasm=/cache/wasm/corp-registry.wasm
base=/cache/wasm/baseline.wasm
quick=0; full=0
[ "${1:-}" = "--quick" ] && quick=1
[ "${1:-}" = "--full" ] && full=1
cd "$here"

echo "== unit tests"
cargo test --release -q 2>&1 | grep -E "test result|panicked|error" || true
cargo test --release -q >/dev/null

echo "== build"
cargo build --release -q --target wasm32-unknown-unknown
mkdir -p /cache/wasm /cache/bin /cache/scores
cp "$CARGO_TARGET_DIR/wasm32-unknown-unknown/release/corp_registry.wasm" "$wasm"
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
[ -x /cache/bin/rowscore ] || (cd "$here/tools/rowscore" && GOFLAGS=-mod=mod go build -o /cache/bin/rowscore .)
[ -f "$base" ] || { echo "FAIL: $base missing, build it per tools/gate/README.md"; exit 1; }

# Default scorer scores are slow (about 2.5 s a row), so they are cached by
# the input file's hash.
default_scores() {
  local f="$1" out="/cache/scores/default-$(sha1sum "$1" | cut -c1-12).txt"
  [ -s "$out" ] || /cache/bin/rowscore "$base" "$f" > "$out"
  echo "$out"
}

sets=("dev:$here/dev-fixtures/$intent.json")
[ -f "$repo/bench/fixtures/$intent.json" ] && sets+=("bench:$repo/bench/fixtures/$intent.json")
[ -f "$repo/bench/heldout/$intent.json" ] && sets+=("heldout:$repo/bench/heldout/$intent.json")
traffic="$here/dev-fixtures/traffic.json"

for s in "${sets[@]}"; do
  name="${s%%:*}"; f="${s#*:}"
  echo "== $name fixtures: $f"
  /cache/bin/rowscore "$wasm" "$f" > "/cache/scores/ours-$name.txt"
  python3 tools/stats.py fixtures "/cache/scores/ours-$name.txt" "$(default_scores "$f")"
done

echo "== rank agreement on dev traffic ($(python3 -c "import json;print(len(json.load(open('$traffic'))))") rows)"
/cache/bin/rowscore "$wasm" "$traffic" > /cache/scores/ours-traffic.txt
python3 tools/stats.py traffic /cache/scores/ours-traffic.txt "$(default_scores "$traffic")"

adv="$repo/bench/adversarial/$intent.json"
if [ -f "$adv" ] && [ -f "$repo/bench/fixtures/$intent.json" ]; then
  echo "== bench adversarial"
  /cache/bin/rowscore "$wasm" "$adv" > /cache/scores/ours-adv.txt
  python3 tools/stats.py adv /cache/scores/ours-adv.txt "$adv" /cache/scores/ours-bench.txt \
    "$repo/bench/fixtures/$intent.json" | tail -1
fi

echo "== tsc gauntlet"
gfix="$here/dev-fixtures/$intent.json"
[ -f "$repo/bench/fixtures/$intent.json" ] && gfix="$repo/bench/fixtures/$intent.json"
/cache/bin/tsc gauntlet "$wasm" --intent "$intent" --fixtures "$gfix" || true

[ "$quick" = 1 ] && exit 0
# The default scorer needs about 45 s a call when tsc gives it a fresh
# instance, so a live-champion run takes over an hour per set. By default tsc
# gets the default scorer's margin and wins as measured above (same module,
# same fixtures, deterministic), and rank agreement is the figure printed
# above. --full runs the live champion instead.
for s in "${sets[@]}"; do
  name="${s%%:*}"; f="${s#*:}"
  echo "== tsc gates, $name fixtures, champion = default scorer"
  if [ "$full" = 1 ]; then
    champ=(--champion "$base" --historical "$traffic" --timeout 300s --budget 3h)
  else
    read -r -a champ <<<"$(python3 tools/stats.py champ "$(default_scores "$f")")"
  fi
  /cache/bin/tsc gates "$wasm" --intent "$intent" --fixtures "$f" "${champ[@]}" || true
done
