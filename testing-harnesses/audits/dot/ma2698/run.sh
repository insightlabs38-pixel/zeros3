#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2698/run.exit || exit 0
source=ma2667/stage/baseline.go;test "$(git hash-object "$source")" = fdb3c553890488ad1c9da2f38c94a96513e60944
export TMPDIR="$r/ma2698/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2698_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2698_CMAKE_B="$r/lr735/fixture/cmake-4.3.6.tar.gz"
python3 ma2698/extract.py "$source" ma2698/src/plan.go
gofmt -w ma2698/heaps_test.go ma2698/src/plan.go
cp ma2698/heaps_test.go ma2698/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2698/src/*.go "$MA2698_CMAKE" "$MA2698_CMAKE_B");$GOMAXPROCS"
cd ma2698/src
run_phase focus ../raw/focus.log go test plan.go heaps_test.go -v -run '^TestMA2698ExactNextUseTraces$' -timeout=160s
run_phase bench ../raw/bench.log go test plan.go heaps_test.go -run '^$' -bench '^BenchmarkMA2698NextUsePlan$' -benchmem -benchtime=45ms -count=4 -timeout=220s
run_phase race ../raw/race.log go test -race plan.go heaps_test.go -v -run '^TestMA2698ExactNextUseTraces$' -timeout=190s
printf '0\n' >../run.exit
