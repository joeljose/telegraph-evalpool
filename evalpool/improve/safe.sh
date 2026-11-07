#!/usr/bin/env bash
# Run the improvement test with caps, on a machine that is doing other work. The container gets
# 5 GB of RAM and no swap, 4 CPUs and low CPU priority. A guard stops it if the machine runs short.
#   evalpool/improve/safe.sh --tag judgment-e6 --epochs 6 --patience 2 --intents A,B
set -euo pipefail
cd "$(dirname "$0")/../.."
name="improve-$$"
min_avail_kb=$((2 * 1024 * 1024)); max_temp=85
export MLRUN_DOCKER_ARGS="--name $name --memory=5g --memory-swap=5g --cpus=4 --cpu-shares=256"
toolchain/mlrun python -I evalpool/improve/run.py "$@" &
job=$!
trap 'docker stop -t 5 "$name" >/dev/null 2>&1 || true' INT TERM
while kill -0 "$job" 2>/dev/null; do
  avail=$(awk '/MemAvailable/{print $2}' /proc/meminfo)
  temp=$(nvidia-smi --query-gpu=temperature.gpu --format=csv,noheader 2>/dev/null || echo 0)
  if [ "$avail" -lt "$min_avail_kb" ] || [ "$temp" -gt "$max_temp" ]; then
    echo "guard: stopping, MemAvailable ${avail} kB, GPU ${temp} C"
    docker stop -t 5 "$name" >/dev/null 2>&1 || true
    wait "$job" || true
    exit 3
  fi
  sleep 15
done
wait "$job"
