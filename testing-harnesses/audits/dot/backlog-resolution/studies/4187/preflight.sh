#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4186_FIXTURES="$base/zs-fits4186" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fits-pre4187.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("bytes";"compress/gzip";"context";"crypto/sha256";"fmt";"io";"math")';cat studies/4187/implementation.go.txt; } > "$w/fits.go"
cp studies/4187/regression_test.go "$w/"
set +e
(cd "$w";go test -v fits.go regression_test.go) >studies/4187/out/preflight.txt 2>studies/4187/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4187/out/preflight.exit;exit "$x"
