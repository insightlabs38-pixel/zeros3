#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4741_ROOT="$base/zs-duckdb4738" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4758_ROOT="$base/zs-duckdb4758" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4764.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"strings";"unicode/utf8")';cat studies/4719/implementation.go.txt studies/4741/implementation.go.txt studies/4743/implementation.go.txt studies/4745/implementation.go.txt studies/4747/implementation.go.txt; } >"$w/duckdb.go"
python studies/4760/transform.py "$w/duckdb.go" --extract
python studies/4764/transform.py "$w/duckdb.go" --extract
cp studies/4764/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4764/out/preflight.txt 2>studies/4764/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4764/out/preflight.exit;exit "$x"
