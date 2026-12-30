#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4741_ROOT="$base/zs-duckdb4738" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4773_ROOT="$base/zs-duckdb4773" ZS4782_ROOT="$base/zs-duckdb4782" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4781.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"strings";"unicode/utf8")';cat studies/4719/implementation.go.txt studies/4741/implementation.go.txt studies/4743/implementation.go.txt; } >"$w/duckdb.go"
for n in 4775 4781;do mkdir "$w/$n";cp studies/$n/transform.py studies/$n/implementation.go.txt "$w/$n/";python "$w/$n/transform.py" "$w/duckdb.go" --extract;done
cp studies/4781/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4781/out/preflight.txt 2>studies/4781/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4781/out/preflight.exit;exit "$x"
