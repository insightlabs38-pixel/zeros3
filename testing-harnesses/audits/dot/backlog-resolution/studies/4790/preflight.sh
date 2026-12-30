#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4741_ROOT="$base/zs-duckdb4738" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4773_ROOT="$base/zs-duckdb4773" ZS4786_ROOT="$base/zs-duckdb4786" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4790.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"strings";"unicode/utf8")';cat studies/4719/implementation.go.txt studies/4741/implementation.go.txt studies/4743/implementation.go.txt; } >"$w/duckdb.go"
mkdir "$w/4775";cp studies/4775/transform.py studies/4775/implementation.go.txt "$w/4775/";python "$w/4775/transform.py" "$w/duckdb.go" --extract;cat studies/4776/implementation.go.txt studies/4788/implementation.go.txt studies/4790/implementation.go.txt >> "$w/duckdb.go"
cp studies/4790/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4790/out/preflight.txt 2>studies/4790/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4790/out/preflight.exit;exit "$x"
