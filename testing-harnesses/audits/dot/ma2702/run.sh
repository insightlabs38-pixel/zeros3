#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2702/run.exit || exit 0
test "$(cat ma2694/run.exit)" = 0
export TMPDIR="$r/ma2702/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2688_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2694_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2694_CURL="$r/lr735/fixture/curl-8.23.0.tar.gz"
source=ma2667/stage/baseline.go
test "$(git hash-object "$source")" = fdb3c553890488ad1c9da2f38c94a96513e60944
python3 ma2702/extract.py "$source" ma2702/src/stock.go
gofmt -w ma2702/skew_guard_test.go
cp ma2688/sort_plan_test.go ma2694/guard_test.go ma2702/skew_guard_test.go ma2702/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2702/src/*.go "$MA2688_CMAKE" "$MA2694_CMAKE" "$MA2694_CURL");$GOMAXPROCS"
cd ma2702/src
files=(stock.go sort_plan_test.go guard_test.go skew_guard_test.go)
run_phase focus ../raw/focus.log go test "${files[@]}" -v -run '^TestMA2702SkewGuardExact$'
run_phase bench ../raw/bench.log go test "${files[@]}" -run '^$' -bench '^BenchmarkMA2702SkewSort$' -benchmem -benchtime=80ms -count=5 -timeout=180s
run_phase race ../raw/race.log go test -race "${files[@]}" -v -run '^TestMA2702SkewGuardExact$'
printf '0\n' >../run.exit
