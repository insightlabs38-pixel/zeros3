#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test "$(cat ma2723/run.exit)" = 0
test ! -f ma2723/physical.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2723/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma2723/src
test "$(git hash-object zeros3.go)" = "$(cat ../raw/engine.blob)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go {consolidate,stock_consolidate,zeros3}_test.go);$GOMAXPROCS"
run_phase physical ../raw/physical.log go test -short -v -run '^TestMA2723PhysicalTierMergeExact$' -count=1 -timeout=120s
run_phase physical-race ../raw/physical-race.log go test -race -short -v -run '^TestMA2723PhysicalTierMergeExact$' -count=1 -timeout=155s
printf '0\n' >../physical.exit
