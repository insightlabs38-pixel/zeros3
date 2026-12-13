#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2545/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cp ma2545/bad_test.go ma2545/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2545/tmp/bad_test.go)"
(cd ma2545;run_phase method raw/method.log go test -v -run '^TestMA2545InvalidMembership$' -benchtime=50ms -count=1 -timeout=75s tmp/*.go)
test "$(grep -c 'MA2545 lane=' ma2545/raw/method.log)" = 60
printf '0\n' >ma2545/run.exit
