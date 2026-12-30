#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/ma13-4952.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("sync";"slices")';cat studies/4952/extracted-types.go.txt studies/4952/implementation.go.txt; }>"$w/cache.go"
cp studies/4952/regression_test.go studies/4952/stock_oracle_test.go "$w/"
set +e
(cd "$w";go test -run "^$" -bench "^BenchmarkVerifiedBodyVictim4952$" -benchtime=1000x -count=5 cache.go regression_test.go stock_oracle_test.go)>studies/4952/out/bench.txt 2>studies/4952/out/bench-error.txt
x=$?;set -e;echo "$x" >studies/4952/out/bench.exit;exit "$x"
