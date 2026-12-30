#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4773_ROOT="$base/zs-duckdb4773" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4778.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"container/list";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sync")';cat studies/4719/implementation.go.txt studies/4770/implementation.go.txt; } >"$w/duckdb.go"
mkdir "$w/4778";cp studies/4778/transform.py studies/4778/implementation.go.txt "$w/4778/";python "$w/4778/transform.py" "$w/duckdb.go" --extract
cp studies/4778/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4778/out/preflight.txt 2>studies/4778/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4778/out/preflight.exit;exit "$x"
