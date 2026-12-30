#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4336_INPUT="$base/zs-mseed4336" ZS4352_INPUT="$base/zs-mseed4352" ZS4341_INPUT="$base/zs-mseed4341" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/jls-pre4343.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"strings";"time")';cat studies/4338/implementation.go.txt studies/4343/implementation.go.txt; } > "$w/codec.go"
cp studies/4343/regression_test.go studies/4343/large_holdout_test.go "$w/"
set +e
(cd "$w";go test -v codec.go regression_test.go large_holdout_test.go) >studies/4343/out/preflight.txt 2>studies/4343/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4343/out/preflight.exit;exit "$x"
