#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4182_FIXTURES="$base/zs-fits4182" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/fits-pre4183.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"io";"math";"math/bits";"encoding/binary")';cat studies/4183/implementation.go.txt; } > "$w/rice.go"
cp studies/4183/regression_test.go "$w/"
set +e
(cd "$w";go test -v rice.go regression_test.go) >studies/4183/out/preflight.txt 2>studies/4183/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4183/out/preflight.exit;exit "$x"
