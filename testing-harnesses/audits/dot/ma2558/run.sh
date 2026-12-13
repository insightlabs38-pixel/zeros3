#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2558/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cp ma2558/state_test.go ma2558/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2558/tmp/state_test.go)"
(cd ma2558;run_phase method raw/method.log go test -v -run '^TestMA2558PerWorkerHashReuse$' -benchtime=50ms -count=1 -timeout=75s tmp/*.go)
test "$(grep -c 'MA2558 width=' ma2558/raw/method.log)" = 36
printf '0\n' >ma2558/run.exit
