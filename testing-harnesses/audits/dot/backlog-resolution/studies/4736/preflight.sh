#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4734_ROOT="$base/zs-duckdb4734-restored" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4736.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4736/implementation.go.txt; } >"$w/duckdb.go"
cp studies/4736/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4736/out/preflight.txt 2>studies/4736/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4736/out/preflight.exit;exit "$x"
