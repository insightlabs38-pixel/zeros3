#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
python studies/3701/producer.py "$base" > studies/3701/out/producer.json
cmp studies/3701/out/producer.json studies/3700/out/result.json
w=$(mktemp -d "$TMPDIR/bcj3701.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3701/standalone.go.txt studies/3701/inverse.go.txt > "$w/main.go"
go run "$w/main.go" "$base/zs-bcj-fixtures3701" > studies/3701/out/result.json
