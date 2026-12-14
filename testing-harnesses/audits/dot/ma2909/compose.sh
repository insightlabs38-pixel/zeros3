#!/bin/bash
set -euo pipefail
owner="$1"; dest="$2"
r="$(cd "$(dirname "$0")/.." && pwd)"
work="$(mktemp -d "$r/ma2909/tmp/compose.XXXX")"
trap 'rm -rf -- "$work"' EXIT
cd "$r"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
python3 ma2889/clean.py "$owner" "$work/reserved.go"
python3 ma2891/apply.py "$work/reserved.go" "$work/fused-proto.go"
python3 ma2897/clean.py "$work/fused-proto.go" "$work/fused.go"
python3 ma2896/clean.py "$work/fused.go" "$work/dedup.go"
python3 ma2893/apply.py "$work/dedup.go" "$work/compaction-proto.go"
python3 ma2899/clean.py "$work/compaction-proto.go" "$work/scratch.go"
python3 ma2906/apply.py "$work/scratch.go" "$work/spotless-proto.go"
python3 ma2908/clean.py "$work/spotless-proto.go" "$work/spotless.go"
grep -q "MA2911 exact signed=48" ma2911/raw/byte-proof.txt
python3 ma2911/clean.py "$work/spotless.go" "$dest"
