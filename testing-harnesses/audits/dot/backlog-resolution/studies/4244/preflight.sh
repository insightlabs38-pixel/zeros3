#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4216_INPUT="$base/zs-las4216" ZS4219_INPUT="$base/zs-copc4219" ZS4237_INPUT="$base/zs-laz4237" ZS4239_INPUT="$base/zs-laz4239-b" ZS4243_INPUT="$base/zs-laz4243" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/lazcompose-pre4244.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"math/bits";"slices";"sync")';cat studies/4217/implementation.go.txt studies/4238/implementation.go.txt studies/4242/implementation.go.txt studies/4244/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/las.go"
cp studies/4244/regression_test.go "$w/"
set +e
(cd "$w";go test -v las.go regression_test.go) >studies/4244/out/preflight.txt 2>studies/4244/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4244/out/preflight.exit;exit "$x"
