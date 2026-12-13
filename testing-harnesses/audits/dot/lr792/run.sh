#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr792/run.exit || exit 0
test "$(cat ma2702/run.exit)" = 0
export TMPDIR="$r/lr792/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2688_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
cp ma2702/src/stock.go ma2688/sort_plan_test.go lr792/src/
python3 lr792/generate.py lr792/src/widths_test.go
gofmt -w lr792/width_test.go lr792/src/widths_test.go
cp lr792/width_test.go lr792/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr792/src/*.go "$MA2688_CMAKE");$GOMAXPROCS"
cd lr792/src
run_phase focus ../raw/focus.log go test stock.go sort_plan_test.go widths_test.go width_test.go -v -run '^TestLR792WidthAblationExact$'
run_phase bench ../raw/bench.log go test stock.go sort_plan_test.go widths_test.go width_test.go -run '^$' -bench '^BenchmarkLR792WidthAblation$' -benchmem -benchtime=45ms -count=4 -timeout=220s
run_phase race ../raw/race.log go test -race stock.go sort_plan_test.go widths_test.go width_test.go -v -run '^TestLR792WidthAblationExact$'
printf '0\n' >../run.exit
