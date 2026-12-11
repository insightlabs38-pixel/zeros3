#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
cp ma1539/progress_test.go ma1539/src/
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=600MiB GOTOOLCHAIN=local GOCACHE="$d/cache" GO111MODULE=off
cd ma1539/src
go test -v -run '^TestExactAccounting$' -count=1 | tee ../raw/focused.log
go test -run '^$' -bench '^BenchmarkProgressOverhead$' -benchtime=200ms -count=1 | tee ../raw/benchmark.log
test "$(grep -c '^BenchmarkProgressOverhead/' ../raw/benchmark.log)" = 30
printf '0\n' >../run.exit
