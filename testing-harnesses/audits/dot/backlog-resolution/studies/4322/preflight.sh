#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4311_INPUT="$base/zs-jls4311" ZS4317_INPUT="$base/zs-jls4317" ZS4320_INPUT="$base/zs-jls4320" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/jls-pre4322.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary")';cat studies/4313/implementation.go.txt studies/4315/implementation.go.txt; } > "$w/codec.go"
python studies/4322/materialize.py "$w/codec.go";cp studies/4322/native.patch studies/4322/out/extracted.patch;(cd "$w";mv codec.go zeros3.go;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4322/out/extracted.patch)
rm studies/4322/native.patch
cp studies/4322/regression_test.go "$w/";cp studies/4315/regression_test.go "$w/original_test.go";cp studies/4315/large_holdout_test.go "$w/custom_test.go"
set +e
(cd "$w";go test -v zeros3.go regression_test.go original_test.go custom_test.go) >studies/4322/out/preflight.txt 2>studies/4322/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4322/out/preflight.exit;exit "$x"
