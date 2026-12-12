#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2325/run.exit)" = 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2325/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cd ma2325/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2325_test.go);$GOMAXPROCS"
phase='^Test(MA2325BorrowingPreservesWholePriority|DF23DiskCacheRestart)$'
run_phase race ../raw/race.log go test -race -short -v -run "$phase" -count=1 -timeout=150s
printf '0\n' >../focus.exit
