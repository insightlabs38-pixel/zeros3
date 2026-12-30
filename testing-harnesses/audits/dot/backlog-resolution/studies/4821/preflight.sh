#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4817_ROOT="$base/zs-pg4817" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4821.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math")';cat studies/4794/implementation.go.txt studies/4819/implementation.go.txt studies/4821/implementation.go.txt; } >"$w/pg.go"
cp studies/4821/regression_test.go "$w/"
set +e
(cd "$w";go test -v pg.go regression_test.go)>studies/4821/out/preflight.txt 2>studies/4821/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4821/out/preflight.exit;exit "$x"
