#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2617/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2617/generate.py "$base" ma2617/tmp/planner.go micro
cp ma2617/dedupe_test.go ma2617/tmp/
gofmt -w ma2617/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2617/tmp/*.go);$GOMAXPROCS"
export MA2617_cmake="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs" MA2617_curl="$PWD/lr735/tmp/curl-8.24.0-gzip.refs"
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$MA2617_cmake" "$MA2617_curl")"
run_phase plans ma2617/raw/plans.log go test -v -run '^TestMA2617' -count=1 -timeout=180s ma2617/tmp/*.go
test "$(grep -c 'MA2617 fixture=' ma2617/raw/plans.log)" = 140
printf '0\n' >ma2617/run.exit
