#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 ZS4696_FILE="$base/zs-lmdb4696/source/data.mdb" ZS4689_BASE="$base"
w=$(mktemp -d "$TMPDIR/lmdb4697.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort")';cat studies/4691/implementation.go.txt studies/4693/implementation.go.txt; } >"$w/lmdb.go"
python studies/4697/materialize.py "$w/lmdb.go" --extract
cp studies/4696/scale_test.go "$w/";cp studies/4697/large_holdout_test.go "$w/prior_test.go";cp studies/4693/regression_test.go "$w/point_test.go"
set +e
(cd "$w";go test -v -bench=BenchmarkLMDB09Large4696 -benchtime=3x -count=3 lmdb.go scale_test.go prior_test.go point_test.go)>studies/4697/out/preflight.txt 2>studies/4697/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4697/out/preflight.exit;exit "$x"
