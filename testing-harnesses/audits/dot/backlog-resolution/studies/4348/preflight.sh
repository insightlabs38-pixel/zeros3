#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4252_INPUT="$base/zs-fits4252" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/tess4348.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4348/reference_test.go "$w/"
export ZS4348_OUTPUT="${ZS4348_OUTPUT:-/tmp/zs-resume/studies/4348/out/result.json}"
(cd "$w";go test -v reference_test.go)
