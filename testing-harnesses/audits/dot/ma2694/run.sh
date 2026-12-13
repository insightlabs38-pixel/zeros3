#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2694/run.exit || exit 0
test "$(cat ma2688/run.exit)" = 0
export TMPDIR="$r/ma2694/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2688_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2694_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2694_CURL="$r/lr735/fixture/curl-8.23.0.tar.gz"
source=ma2667/stage/baseline.go
test "$(git hash-object "$source")" = fdb3c553890488ad1c9da2f38c94a96513e60944
python3 ma2694/extract.py "$source" ma2694/src/stock.go
gofmt -w ma2694/guard_test.go
cp ma2688/sort_plan_test.go ma2694/guard_test.go ma2694/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2694/src/*.go "$MA2688_CMAKE" "$MA2694_CMAKE" "$MA2694_CURL");$GOMAXPROCS"
cd ma2694/src
run_phase focus ../raw/focus.log go test stock.go sort_plan_test.go guard_test.go -v -run '^TestMA2694GuardedSortExact$'
run_phase bench ../raw/bench.log go test stock.go sort_plan_test.go guard_test.go -run '^$' -bench '^BenchmarkMA2694GuardedSort$' -benchmem -benchtime=40ms -count=4 -timeout=220s
run_phase race ../raw/race.log go test -race stock.go sort_plan_test.go guard_test.go -v -run '^(TestMA2694GuardedSortExact|TestMA2688PlannerOrderExact)$'
printf '0\n' >../run.exit
