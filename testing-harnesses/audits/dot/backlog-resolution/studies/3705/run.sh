#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
python studies/3705/producer.py "$base" > studies/3705/out/producer.json
cmp studies/3705/out/producer.json studies/3703/out/result.json
w=$(mktemp -d "$TMPDIR/xzchain3705.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3705/standalone.go.txt studies/3701/inverse.go.txt studies/3705/pipeline.go.txt >"$w/main.go"
go run "$w/main.go" "$base/zs-xz-chain3705" studies/3705/out/producer.json >studies/3705/out/result.json
