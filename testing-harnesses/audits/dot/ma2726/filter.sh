#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test "$(cat ma2726/run.exit)" = 0
test ! -f ma2726/filter.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2726/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma2726/src
test "$(git hash-object zeros3.go)" = "$(cat ../raw/engine.blob)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go {pack_batch_views,stock_plan}_test.go);$GOMAXPROCS"
run_phase filter ../raw/filter.log go test -short -v -run '^TestMA2726CarryFilterExact$' -count=1 -timeout=110s
run_phase filter-bench ../raw/filter-bench.log go test -short -run '^$' -bench '^BenchmarkMA2726CarryFilter$' -benchmem -benchtime=120ms -count=4 -timeout=135s
run_phase filter-race ../raw/filter-race.log go test -race -short -v -run '^TestMA2726CarryFilterExact$' -count=1 -timeout=120s
printf '0\n' >../filter.exit
