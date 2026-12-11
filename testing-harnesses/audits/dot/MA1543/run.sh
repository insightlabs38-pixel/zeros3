#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
base=recovery-df7172/src/zeros3.go
test "$(git hash-object "$base")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
python3 ma1543/generate.py "$base"
cp ma1543/request_test.go ma1543/src/
printf 'module audit-requestshape\n\ngo 1.27\n' >ma1543/src/go.mod
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=600MiB GOTOOLCHAIN=local GOCACHE="$d/cache"
cd ma1543/src
go test -v -run '^TestExactURLsAndRanges$' -count=1 | tee ../raw/focused.log
grep -q '^--- PASS' ../raw/focused.log
go test -run '^$' -bench '^BenchmarkBuildS3Request$' -benchtime=100ms -count=1 | tee ../raw/benchmark.log
test "$(grep -c '^BenchmarkBuildS3Request/' ../raw/benchmark.log)" = 24
printf '0\n' >../run.exit
