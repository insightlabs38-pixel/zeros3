#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4407_INPUT="$base/zs-grib4407" ZS4421_INPUT="$base/zs-grib4421" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/png4420.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"math";"encoding/binary";"hash/crc32";"compress/zlib";"io")';cat studies/4420/implementation.go.txt; } > "$w/png.go"
cp studies/4420/regression_test.go "$w/"
set +e
(cd "$w";go test -v png.go regression_test.go) >studies/4420/out/preflight.txt 2>studies/4420/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4420/out/preflight.exit;exit "$x"
