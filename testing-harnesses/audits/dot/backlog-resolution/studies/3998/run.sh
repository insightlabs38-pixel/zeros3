#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d "$base/zs-3998.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3996/experiment.py "$w" >"$w/producer.json";cmp studies/3996/out/result.json "$w/producer.json"
python studies/3998/experiment.py "$w"
