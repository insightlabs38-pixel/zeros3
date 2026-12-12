#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2327/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2327/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cd ma2327/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2327_test.go);$GOMAXPROCS"
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2325BorrowingPreservesWholePriority|DF23DiskCacheRestart)$' -count=1 -timeout=150s
printf '0\n' >../focus.exit
