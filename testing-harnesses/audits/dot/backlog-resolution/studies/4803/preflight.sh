#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4802_ROOT="$base/zs-pg4802" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4803.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"errors")';sed -n '188378,188497p;188587,188624p' /tmp/zs-base235/zeros3.go;cat studies/4803/implementation.go.txt; } >"$w/pg.go"
cp studies/4803/regression_test.go "$w/"
set +e
(cd "$w";go test -v pg.go regression_test.go)>studies/4803/out/preflight.txt 2>studies/4803/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4803/out/preflight.exit;exit "$x"
