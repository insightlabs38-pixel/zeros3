#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2356/run.exit)" = 0
e="$(git hash-object ma2356/src/zeros3.go)"
test -n "$e"
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2356/generate-test.py ma2318/ma2318_test.go ma2356/src/ma2356_test.go
gofmt -w ma2356/src/ma2356_test.go
cd ma2356/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2356_test.go);$GOMAXPROCS"
run_phase state ../raw/table-state.log go test -short -v -run '^TestMA2356TableScratch$' -count=1 -timeout=90s
grep -q '^--- PASS: TestMA2356TableScratch' ../raw/table-state.log
