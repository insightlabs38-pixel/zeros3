#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4374_INPUT="$base/zs-grib4374" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/grib-product4394.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"hash";"sync";"encoding/binary")';cat studies/4377/implementation.go.txt studies/4394/implementation.go.txt studies/4179/preflight-stub.go.txt; } > "$w/grib.go"
cp studies/4394/regression_test.go "$w/"
set +e
(cd "$w";go test -v grib.go regression_test.go) >studies/4394/out/preflight.txt 2>studies/4394/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4394/out/preflight.exit;exit "$x"
