#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/refs4685.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("crypto/sha256";"encoding/binary";"fmt";"sort")';cat studies/4685/implementation.go.txt; } >"$w/refs.go"
cp studies/4685/regression_test.go "$w/"
set +e
(cd "$w";go test -v refs.go regression_test.go)>studies/4685/out/preflight.txt 2>studies/4685/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4685/out/preflight.exit;exit "$x"
