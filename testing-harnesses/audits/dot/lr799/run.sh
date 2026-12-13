#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr799/run.exit || exit 0
test "$(cat lr796/run.exit)" = 0
export TMPDIR="$r/lr799/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
python3 lr799/generate.py lr796/sparse_align_test.go lr799/src/flat_solver_test.go
gofmt -w lr799/{src/flat_solver_test.go,flat_positions_test.go}
cp lr796/sparse_align_test.go lr794/align_test.go lr799/flat_positions_test.go lr799/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr799/src/*.go);$GOMAXPROCS"
cd lr799/src
files=(sparse_align_test.go align_test.go flat_solver_test.go flat_positions_test.go)
run_phase focus ../raw/focus.log go test "${files[@]}" -v -run '^TestLR799FlatPositionsProduceIdenticalSchedules$'
run_phase bench ../raw/bench.log go test "${files[@]}" -run '^$' -bench '^BenchmarkLR799SparsePositions$' -benchmem -benchtime=100ms -count=4 -timeout=170s
run_phase race ../raw/race.log go test -race "${files[@]}" -v -run '^TestLR799FlatPositionsProduceIdenticalSchedules$'
printf '0\n' >../run.exit
