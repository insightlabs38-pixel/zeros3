#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4614_INPUT="$base/zs-ufs4614" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/ufs4617.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"sort";"strings";"unicode/utf8")';cat studies/4617/implementation.go.txt; } >"$w/ufs.go"
cp studies/4617/regression_test.go "$w/"
set +e
(cd "$w";go test -v ufs.go regression_test.go)>studies/4617/out/preflight.txt 2>studies/4617/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4617/out/preflight.exit;exit "$x"
