#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
w=$(mktemp -d "$base/zs-native-stage-tmp/arrow4172.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4172/producer.py "$base/zs-alp-actual3175" "$w"
for d in "$w"/*;do
 python studies/4172/model.py "$d" "$d/manifest.json" > "studies/4172/out/$(basename "$d").json"
done
python studies/4172/summarize.py studies/4172/out > studies/4172/out/summary.json
