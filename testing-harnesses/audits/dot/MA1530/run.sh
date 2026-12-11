#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
base=recovery-df7172/src/zeros3.go
test "$(git hash-object "$base")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
python3 ma1530/generate.py "$base"
cp ma1530/planner_test.go ma1530/src/
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=600MiB GOTOOLCHAIN=local GOCACHE="$d/cache" GO111MODULE=off
cd ma1530/src
go test -v -run '^TestExactGroups$' -count=1 | tee ../raw/focused.log
go test -run '^$' -bench '^BenchmarkExactGroups$' -benchtime=80ms -count=3 | tee ../raw/benchmark.log
test "$(grep -c '^BenchmarkExactGroups/' ../raw/benchmark.log)" = 90
printf '0\n' >../run.exit
