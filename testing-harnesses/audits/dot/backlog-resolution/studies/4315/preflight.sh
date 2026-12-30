#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4311_INPUT="$base/zs-jls4311" ZS4317_INPUT="$base/zs-jls4317" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/jls-pre4315.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary")';cat studies/4313/implementation.go.txt studies/4315/implementation.go.txt; } > "$w/codec.go"
cp studies/4315/regression_test.go studies/4315/large_holdout_test.go "$w/"
set +e
(cd "$w";go test -v codec.go regression_test.go large_holdout_test.go) >studies/4315/out/preflight.txt 2>studies/4315/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4315/out/preflight.exit;exit "$x"
