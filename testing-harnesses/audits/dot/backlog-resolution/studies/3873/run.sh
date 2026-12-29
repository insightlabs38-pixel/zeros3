#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
python studies/3873/producer.py "$base" "$base/zs-dag3873-a" >"$w/producer.json"
python studies/3873/producer.py "$base" "$base/zs-dag3873-b" >"$w/producer-replay.json"
cmp studies/3873/out/producer.json "$w/producer.json";cmp "$w/producer.json" "$w/producer-replay.json"
python studies/3873/analyze.py "$base" >"$w/result.json"
python studies/3873/analyze.py "$base" >"$w/replay.json"
cmp studies/3873/out/result.json "$w/result.json";cmp "$w/result.json" "$w/replay.json"
