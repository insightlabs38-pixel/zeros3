#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4204_FIXTURES="$base/zs-keypages4204" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/keypage-pre4204.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"compress/flate";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"strconv")';cat studies/4204/implementation.go.txt; } > "$w/key.go"
cp studies/4204/regression_test.go "$w/"
set +e
(cd "$w";go test -v key.go regression_test.go) >studies/4204/out/preflight.txt 2>studies/4204/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4204/out/preflight.exit;exit "$x"
