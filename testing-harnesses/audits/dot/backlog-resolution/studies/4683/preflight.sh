#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/refs4683.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"math";"slices")';cat studies/4683/implementation.go.txt; } >"$w/refs.go"
cp studies/4683/regression_test.go "$w/"
set +e
(cd "$w";go test -v refs.go regression_test.go)>studies/4683/out/preflight.txt 2>studies/4683/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4683/out/preflight.exit;exit "$x"
