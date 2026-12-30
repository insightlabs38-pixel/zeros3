#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4484_INPUT="$base/zs-hdf4484" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4488.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"compress/zlib")';cat studies/4486/implementation.go.txt studies/4488/implementation.go.txt; } > "$w/hdf.go"
cp studies/4488/regression_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go) >studies/4488/out/preflight.txt 2>studies/4488/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4488/out/preflight.exit;exit "$x"
