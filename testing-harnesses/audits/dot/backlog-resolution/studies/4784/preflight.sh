#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4717_ROOT="$base/zs-duckdb4717b" ZS4773_ROOT="$base/zs-duckdb4773" ZS4761_ROOT="$base/zs-duckdb4761" ZS4758_ROOT="$base/zs-duckdb4758" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duckdb4784.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"strings";"unicode/utf8")';for n in 4719 4741 4743 4745 4747 4749;do cat studies/$n/implementation.go.txt;echo;done; } >"$w/duckdb.go"
for n in 4751 4784;do mkdir "$w/$n";cp studies/$n/transform.py studies/$n/implementation.go.txt "$w/$n/";python "$w/$n/transform.py" "$w/duckdb.go" --extract;done
cp studies/4784/regression_test.go "$w/"
set +e
(cd "$w";go test -v duckdb.go regression_test.go)>studies/4784/out/preflight.txt 2>studies/4784/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4784/out/preflight.exit;exit "$x"
