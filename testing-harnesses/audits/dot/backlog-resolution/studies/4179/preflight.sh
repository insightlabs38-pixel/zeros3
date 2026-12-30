#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4178_FIXTURES="$base/zs-fits4178" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fits-pre4179.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"context";"crypto/sha256";"fmt";"io";"math";"hash";"strconv";"strings";"sync")';cat studies/4179/implementation.go.txt studies/4179/preflight-stub.go.txt; } > "$w/fits.go"
cp studies/4179/regression_test.go "$w/"
set +e
(cd "$w";go test -v fits.go regression_test.go) >studies/4179/out/preflight.txt 2>studies/4179/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4179/out/preflight.exit;exit "$x"
