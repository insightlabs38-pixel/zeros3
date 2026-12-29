#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
if ! test -f "$base/zs-chain3789-a/cut16.sqlite";then
 bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747
 python studies/3789/producer.py "$base/zs-wal3747/base" "$base/zs-chain3789-a" >"$w/prior.json"
 cmp studies/3789/out/producer.json "$w/prior.json"
fi
python studies/3870/producer.py "$base" "$base/zs-temporal3870-a" >"$w/producer.json"
cmp studies/3870/out/producer.json "$w/producer.json"
python studies/3870/producer.py "$base" "$base/zs-temporal3870-b" >"$w/producer-replay.json"
cmp "$w/producer.json" "$w/producer-replay.json"
python studies/3870/analyze.py "$base" >"$w/result.jsonl"
python studies/3870/analyze.py "$base" >"$w/replay.jsonl"
cmp studies/3870/out/result.jsonl "$w/result.jsonl"
cmp "$w/result.jsonl" "$w/replay.jsonl"
