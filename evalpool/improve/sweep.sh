#!/usr/bin/env bash
# Three longer training settings, run one after another. Every setting is reported, not just the best.
set -euo pipefail
cd "$(dirname "$0")/../.."
run() { toolchain/mlrun python -I evalpool/improve/run.py "$@"; }
run --tag e6 --epochs 6 --patience 2
run --tag e6lr2 --epochs 6 --patience 2 --lr 2e-4 --grad-accum 8
run --tag e6lr2r16 --epochs 6 --patience 2 --lr 2e-4 --grad-accum 8 --rank 16
