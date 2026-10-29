#!/usr/bin/env bash
# Tuning loop: fixtures, adversarial, traffic only. Never the held-out set.
set -euo pipefail
cd /repo/scoring/crypto-transfer
export CARGO_TARGET_DIR=/cache/target-crypto GOCACHE=/cache/gocache GOPATH=/cache/gopath
cargo test --release -q 2>&1 | grep -E "test result|panicked" | head -3
cargo build --release -q --target wasm32-unknown-unknown
cp $CARGO_TARGET_DIR/wasm32-unknown-unknown/release/crypto_transfer.wasm /cache/wasm/crypto-transfer.wasm
[ -x /cache/bin/rowscore-crypto ] || (cd tools/rowscore && GOFLAGS=-mod=mod go build -o /cache/bin/rowscore-crypto .)
o=/cache/scores/crypto; mkdir -p $o
B=/repo/bench; I=CRYPTO_TRANSFER_VERIFY; SV=$B/sources/crypto_transfer_baseline_scores_2026-10-27.json
/cache/bin/rowscore-crypto /cache/wasm/crypto-transfer.wasm $B/fixtures/$I.json > $o/ours-fixtures.txt
python3 tools/stats.py saved $SV fixtures $B/fixtures/$I.json > $o/default-fixtures.txt
python3 tools/stats.py fixtures $o/ours-fixtures.txt $o/default-fixtures.txt
/cache/bin/rowscore-crypto /cache/wasm/crypto-transfer.wasm $B/adversarial/$I.json > $o/ours-adv.txt
python3 tools/stats.py adv $o/ours-adv.txt $B/adversarial/$I.json $o/ours-fixtures.txt $B/fixtures/$I.json > $o/adv-report.txt
grep -v "^ok" $o/adv-report.txt || true
/cache/bin/rowscore-crypto /cache/wasm/crypto-transfer.wasm dev-fixtures/traffic.json > $o/ours-traffic.txt
python3 tools/stats.py saved - traffic dev-fixtures/traffic.json > $o/default-traffic.txt
python3 tools/stats.py traffic $o/ours-traffic.txt $o/default-traffic.txt
python3 - <<'PY'
import json
o='/cache/scores/crypto'
s=[float(x) for x in open(f'{o}/ours-fixtures.txt')]
c=json.load(open('/repo/bench/fixtures/CRYPTO_TRANSFER_VERIFY.json'))['cases']
for i,k in enumerate(c):
    sf,g,b=s[3*i:3*i+3]
    flag='LOSS' if g<=b else ('weak' if g<0.6 or b>0.3 else '')
    print(f"{k['id']:7} {k['meta'].get('good_style','-'):13} {k['meta']['bad_kind']:28} good {g:.3f} bad {b:.3f} {flag}")
t=json.load(open('/repo/scoring/crypto-transfer/dev-fixtures/traffic.json'))
ts=[float(x) for x in open(f'{o}/ours-traffic.txt')]
for r,x in zip(t,ts): print(f"traffic {r['case']} {r['miner']:15} default {r['default']:.3f} ours {x:.3f}")
PY
