#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
bash studies/4171/acquire.sh "$base/zs-alp-actual3175"
w=$1
python studies/4172/producer.py "$base/zs-alp-actual3175" "$w"
mkdir -p "$w/independent-dictionary"
python studies/3210/producer.py "$base/zs-alp-actual3175/airports.csv" "$w/independent-dictionary" > "$w/independent-dictionary/manifest.json"
python studies/4173/partition.py "$w"
