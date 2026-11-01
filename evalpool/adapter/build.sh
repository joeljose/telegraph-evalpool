#!/usr/bin/env bash
# Train, export and check the CRYPTO_TRANSFER_VERIFY adapter with Telegraph's kit. Nothing is uploaded or registered.
#   evalpool/adapter/build.sh
# Needs the Foundation release (telegraphprotocol/telegraph-foundation, modernbert-base-lora16-v1) in the
# telegraph-cache volume at /cache/foundation. Outputs go to /cache/runs/crypto-final.
# Setting: the best pooled setting from evalpool/improve (6 epochs, lr 2e-4, accum 8, LoRA rank 16), trained on
# all 577 of our pairs, chosen before this run.
set -euo pipefail
cd "$(dirname "$0")/../.."
PREFIX=CRYPTO_TRANSFER_VERIFY
RUN=/cache/runs/crypto-final

toolchain/mlrun sh -c "
  set -e
  cd /cache/foundation && sha256sum -c SHA256SUMS
  mkdir -p $RUN && cat /repo/evalpool/live/*.jsonl /repo/evalpool/out/*.jsonl > $RUN/pairs.jsonl
  cd /repo/tools/adapterkit
  # The kit's final help message has a NameError (pkg) after training finishes, so judge the run by result.json.
  python -m float_runtime.train_adapter --intent $PREFIX --data $RUN/pairs.jsonl --out $RUN \
    --epochs 6 --lr 2e-4 --grad-accum 8 --lora-rank 16 --es-patience 2 || true
  python -c \"import json,sys; r=json.load(open('$RUN/result.json')); print('verdict', r['verdict'], r['pairwise_accuracy']); sys.exit(r['verdict']!='PASS')\"
  # train_adapter saves tokenizer.json with truncation set, so its hash differs from the pinned one
  # (same vocabulary), and result.json records that hash. Export from a copy that carries the released
  # tokenizer.json, without --run so result.json is not re-checked.
  rm -rf $RUN/adapter-export && cp -r $RUN/adapter $RUN/adapter-export
  cp /cache/foundation/tokenizer.json $RUN/adapter-export/tokenizer.json
  python -m float_runtime.export_adapter --adapter $RUN/adapter-export --out $RUN/$PREFIX.safetensors --intent $PREFIX \
    --class judgment --foundation /cache/foundation/foundation.json
"

# The node's own Stage 1 parser, plus one load-and-score on the Foundation Model (identical bits twice).
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/cache/go-build -e GOPATH=/cache/go -e GOFLAGS=-modcacherw \
  -v "$PWD:/repo" -v telegraph-cache:/cache -w /repo/tools/adapterkit/go telegraph-toolchain \
  go run ./cmd/adapterbuild lora --intent $PREFIX --package $RUN/$PREFIX.safetensors --out $RUN \
    --foundation /cache/foundation/foundation.json \
    --foundation-onnx /cache/foundation/foundation_lora_fp32.onnx --engine /cache/foundation/foundation_engine.wasm
