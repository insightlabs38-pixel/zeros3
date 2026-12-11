#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
test "$(cat ma1530/run.exit)" = 0
python3 ma1536/generate.py
sed 's/{planShort,planSlab}/{planShort,planSlab,planOrdinal}/;s/{planRemoteObjects,planShort,planSlab}/{planRemoteObjects,planShort,planSlab,planOrdinal}/' ma1530/planner_test.go >ma1536/src/planner_test.go
cp ma1536/ordinals*.go ma1536/src/
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=600MiB GOTOOLCHAIN=local GOCACHE="$d/cache" GO111MODULE=off
cd ma1536/src
go test -v -run '^(TestExactGroups|TestDuplicateEqualKeyFallback)$' -count=1 | tee ../raw/focused.log
test "$(grep -c '^--- PASS' ../raw/focused.log)" = 2
go test -run '^$' -bench '^BenchmarkExactGroups/(64|16384)/(one|mixed|many|same-time|standalone)/(2|3)$' -benchtime=80ms -count=3 | tee ../raw/benchmark.log
test "$(grep -c '^BenchmarkExactGroups/' ../raw/benchmark.log)" = 60
printf '0\n' >../run.exit
