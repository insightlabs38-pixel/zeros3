#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4590_INPUT="$base/zs-hfs4590" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hfs4593.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings")';cat studies/4586/implementation.go.txt; } >"$w/hfs.go"
cp studies/4593/regression_test.go "$w/"
set +e
(cd "$w";go test -v hfs.go regression_test.go)>studies/4593/out/preflight.txt 2>studies/4593/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4593/out/preflight.exit;exit "$x"
