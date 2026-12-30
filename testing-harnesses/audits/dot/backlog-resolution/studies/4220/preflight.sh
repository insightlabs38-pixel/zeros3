#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4219_INPUT="$base/zs-copc4219" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/copc-pre4220.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"slices";"sort";"sync")';cat studies/4217/implementation.go.txt studies/4220/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/copc.go"
cp studies/4220/regression_test.go "$w/"
set +e
(cd "$w";go test -v copc.go regression_test.go) >studies/4220/out/preflight.txt 2>studies/4220/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4220/out/preflight.exit;exit "$x"
