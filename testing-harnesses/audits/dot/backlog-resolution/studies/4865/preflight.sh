#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4861_ROOT="$base/zs-pg4861" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4865.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4794/implementation.go.txt studies/4795/implementation.go.txt studies/4854/implementation.go.txt; } >"$w/zeros3.go"
cat studies/4860/implementation.go.txt studies/4863/implementation.go.txt studies/4865/implementation.go.txt >> "$w/zeros3.go";cp studies/4865/regression_test.go "$w/"
set +e
(cd "$w";go test -v zeros3.go regression_test.go)>studies/4865/out/preflight.txt 2>studies/4865/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4865/out/preflight.exit;exit "$x"
