#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
w=$(mktemp -d "$base/zs-native-stage-tmp/arrow4171.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3210/producer.py "$base/zs-alp-actual3175/airports.csv" "$w" > "$w/producer.json"
python studies/4171/producer.py "$w" "$w/producer.json" > studies/4171/out/result.json
