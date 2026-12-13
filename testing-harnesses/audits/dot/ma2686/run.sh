#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2686/run.exit || exit 0
source=ma2667/stage/baseline.go;test "$(git hash-object "$source")" = fdb3c553890488ad1c9da2f38c94a96513e60944
export TMPDIR="$r/ma2686/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2686_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
python3 ma2686/extract.py "$source" ma2686/src/stock.go
gofmt -w ma2686/shape_test.go
cp ma2686/shape_test.go ma2686/src/
cd ma2686/src
go test stock.go shape_test.go -v -run '^TestDescriptorModesExact$' >../raw/focus.log
go test stock.go shape_test.go -run '^$' -bench '^BenchmarkDescriptorModes$' -benchmem -benchtime=55ms -count=5 -timeout=180s >../raw/bench.log
go test -race stock.go shape_test.go -v -run '^TestDescriptorModesExact$' >../raw/race.log
printf '0\n' >../run.exit
