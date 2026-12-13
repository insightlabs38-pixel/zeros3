#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2520/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2510/src/zeros3.go)" = fd703424bb90b740a0d44b75da40b7fbad931b24
(cd lr735;sha256sum -c raw/references.sha256)
python3 ma2520/extract.py ma2510/src/zeros3.go ma2520/tmp/types.go
cp ma2520/reserve_test.go ma2520/tmp/
ls lr735/tmp/curl-8.24.0*refs 
export MA2520_REFS="$PWD/lr735/tmp" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2520/tmp/*.go lr735/raw/references.sha256)"
(cd ma2520;run_phase method raw/method.log go test -v -run '^TestMA2520Reservations$' -benchtime=55ms -count=1 -timeout=90s tmp/*.go)
test "$(grep -c 'MA2520 lane=' ma2520/raw/method.log)" = 165
printf '0\n' >ma2520/run.exit
