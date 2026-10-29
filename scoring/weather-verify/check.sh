#!/usr/bin/env bash
# Build, test and gate the WEATHER_FORECAST_VERIFY module. Runs inside the
# toolchain container, from the repo root:
#
#   toolchain/run scoring/weather-verify/check.sh          # bench sets, traffic, attacks, tsc gates
#   toolchain/run scoring/weather-verify/check.sh --quick  # skip the tsc gates runs
#   NO_DEFAULT=1 toolchain/run scoring/weather-verify/check.sh   # never start the default scorer
#   HELDOUT=1 toolchain/run scoring/weather-verify/check.sh      # also score bench/heldout (final run only)
#
# Needs /cache/wasm/baseline.wasm (the default scorer, see tools/gate/README.md).
# Default scorer scores are read from /cache/scores, keyed by the input file's
# hash. A missing one is computed (minutes to hours) unless NO_DEFAULT=1.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
intent=WEATHER_FORECAST_VERIFY
export CARGO_TARGET_DIR=/cache/target-weather GOCACHE=/cache/gocache GOPATH=/cache/gopath
wasm=/cache/wasm/weather-verify.wasm
base=/cache/wasm/baseline.wasm
rs=/cache/bin/rowscore-weather
quick=0
[ "${1:-}" = "--quick" ] && quick=1
cd "$here"

echo "== unit tests"
cargo test --release -q 2>&1 | grep -E "test result|panicked|error" || true
cargo test --release -q >/dev/null

echo "== build"
cargo build --release -q --target wasm32-unknown-unknown
mkdir -p /cache/wasm /cache/bin /cache/scores
cp "$CARGO_TARGET_DIR/wasm32-unknown-unknown/release/weather_verify.wasm" "$wasm"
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
(cd "$here/tools/rowscore" && GOFLAGS=-mod=mod go build -o "$rs" .)

# Prints the cached default-scorer file for $1, or nothing.
default_scores() {
  local out="/cache/scores/default-$(sha1sum "$1" | cut -c1-12).txt"
  if [ ! -s "$out" ] && [ "${NO_DEFAULT:-0}" != 1 ] && [ -f "$base" ]; then
    "$rs" "$base" "$1" > "$out.tmp" && mv "$out.tmp" "$out"
  fi
  [ -s "$out" ] && echo "$out" || true
}

# Held-out is for the final measurement only: HELDOUT=1 adds it.
sets=("bench:$repo/bench/fixtures/$intent.json")
[ "${HELDOUT:-0}" = 1 ] && sets+=("heldout:$repo/bench/heldout/$intent.json")
for s in "${sets[@]}"; do
  name="${s%%:*}"; f="${s#*:}"
  echo "== $name fixtures: $f"
  "$rs" "$wasm" "$f" > "/cache/scores/weather-ours-$name.txt"
  d="$(default_scores "$f")"
  python3 tools/stats.py fixtures "/cache/scores/weather-ours-$name.txt" "${d:-/cache/scores/weather-ours-$name.txt}" \
    | { [ -n "$d" ] && cat || head -1; }
done

traffic="$here/dev-fixtures/traffic.json"
echo "== rank agreement on stand-in traffic ($(python3 -c "import json;print(len(json.load(open('$traffic'))))") rows)"
"$rs" "$wasm" "$traffic" > /cache/scores/weather-ours-traffic.txt
d="$(default_scores "$traffic")"
if [ -n "$d" ]; then
  python3 tools/stats.py traffic /cache/scores/weather-ours-traffic.txt "$d"
else
  echo "default scorer not measured on $traffic"
fi

adv="$repo/bench/adversarial/$intent.json"
echo "== bench adversarial"
"$rs" "$wasm" "$adv" > /cache/scores/weather-ours-adv.txt
python3 tools/stats.py adv /cache/scores/weather-ours-adv.txt "$adv"

echo "== tsc gauntlet"
/cache/bin/tsc gauntlet "$wasm" --intent "$intent" --fixtures "$repo/bench/fixtures/$intent.json" || true

[ "$quick" = 1 ] && exit 0
# tsc gets the default scorer's margin and wins as measured (same module,
# same fixtures, deterministic) instead of loading it as a live champion,
# which costs about 45 s a call.
for s in "${sets[@]}"; do
  name="${s%%:*}"; f="${s#*:}"
  d="$(default_scores "$f")"
  [ -n "$d" ] || { echo "== tsc gates, $name: default scorer not measured, skipped"; continue; }
  echo "== tsc gates, $name fixtures, champion = default scorer"
  read -r -a champ <<<"$(python3 tools/stats.py champ "$d")"
  /cache/bin/tsc gates "$wasm" --intent "$intent" --fixtures "$f" "${champ[@]}" || true
done
