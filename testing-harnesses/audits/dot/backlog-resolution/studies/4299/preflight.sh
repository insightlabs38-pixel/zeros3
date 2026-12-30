#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4296_INPUT="$base/zs-dicom4296" ZS4298_INPUT="$base/zs-dicom4298" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fits-pre4299.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"sync";"strings";"strconv";"context";"crypto/sha256";"fmt";"io";"math";"encoding/binary")';cat studies/4299/implementation.go.txt studies/4166/preflight-stub.go.txt; } > "$w/rice.go"
cp studies/4299/regression_test.go "$w/"
set +e
(cd "$w";go test -v rice.go regression_test.go) >studies/4299/out/preflight.txt 2>studies/4299/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4299/out/preflight.exit;exit "$x"
