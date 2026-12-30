#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4443_INPUT="$base/zs-h5sz4443" ZS4451_INPUT="$base/zs-h5sz4451" ZS4446_INPUT="$base/zs-h5sz4446" ZS4461_INPUT="$base/zs-hdf4461" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4460.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo 'package main';echo 'import("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"sort";"strings")';cat studies/4460/implementation.go.txt; } > "$w/hdf.go"
cp studies/4460/regression_test.go studies/4460/large_holdout_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go large_holdout_test.go) >studies/4460/out/preflight.txt 2>studies/4460/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4460/out/preflight.exit;exit "$x"
