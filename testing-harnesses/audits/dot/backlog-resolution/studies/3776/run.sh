#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/xz3776.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3776/standalone.go.txt >"$w/main.go"
sed '/^func decodeXZConcatenated3613(/,$d' studies/3613/outer.go.txt >>"$w/main.go"
sed '/^func DecodeXZConcatenated(/,$d' studies/3775/outer.go.txt >>"$w/main.go"
go run "$w/main.go" studies/3775/out/producers.json
