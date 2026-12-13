#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2529/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
(cd lr735;sha256sum -c raw/references.sha256)
cp ma2529/reverse_test.go ma2529/tmp/
export MA2529_REFS="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2529/tmp/*.go lr735/raw/references.sha256)"
(cd ma2529;run_phase method raw/method.log go test -v -run '^TestMA2529MembershipCost$' -benchtime=45ms -count=1 -timeout=85s tmp/*.go)
test "$(grep -c 'MA2529 lane=' ma2529/raw/method.log)" = 108
printf '0\n' >ma2529/run.exit
