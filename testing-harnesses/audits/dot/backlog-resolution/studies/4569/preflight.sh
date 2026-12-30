#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4566_INPUT="$base/zs-f2fs4566" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/f2fs4569.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"sort")';cat studies/4569/implementation.go.txt; } >"$w/f2fs.go"
cp studies/4569/regression_test.go "$w/"
set +e
(cd "$w";go test -v f2fs.go regression_test.go) >studies/4569/out/preflight.txt 2>studies/4569/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4569/out/preflight.exit;exit "$x"
