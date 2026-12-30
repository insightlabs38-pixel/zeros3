#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/duck4955pre.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("context";"fmt";"hash";"io")';sed -n '/^type duckDBCheckpointVerifiedReader struct/,/^\/\/ PublishDuckDBCheckpointTree/{/^\/\/ PublishDuckDBCheckpointTree/d;p;}' studies/4955/implementation.go.txt; } >"$w/reader.go"
cp studies/4955/large_holdout_test.go "$w/reader_test.go"
set +e
(cd "$w";go test -v reader.go reader_test.go)>studies/4955/out/preflight.txt 2>studies/4955/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4955/out/preflight.exit;exit "$x"
