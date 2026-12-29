#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/xz3773.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3773/standalone.go.txt studies/3771/leads.go.txt >"$w/main.go"
go run "$w/main.go" "$base/zs-xz-chain3705" studies/3705/out/producer.json
