#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2688/run.exit || exit 0
source=ma2667/stage/baseline.go;test "$(git hash-object "$source")" = fdb3c553890488ad1c9da2f38c94a96513e60944
export TMPDIR="$r/ma2688/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2688_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
python3 ma2688/extract.py "$source" ma2688/src/stock.go
gofmt -w ma2688/sort_plan_test.go
cp ma2688/sort_plan_test.go ma2688/src/
cd ma2688/src
go test stock.go sort_plan_test.go -v -run '^TestMA2688PlannerOrderExact$' >../raw/focus.log
go test stock.go sort_plan_test.go -run '^$' -bench '^BenchmarkMA2688PlannerSort$' -benchmem -benchtime=55ms -count=5 -timeout=180s >../raw/bench.log
go test -race stock.go sort_plan_test.go -v -run '^TestMA2688PlannerOrderExact$' >../raw/race.log
printf '0\n' >../run.exit
