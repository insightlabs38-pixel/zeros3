#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2523/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735;sha256sum -c raw/references.sha256)
python3 ma2523/extract.py ma2508/tmp/base/zeros3.go ma2523/tmp/types.go
cp ma2523/flight_test.go ma2523/tmp/
ls lr735/tmp/curl-8.24.0*refs 
export MA2523_REFS="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2523/tmp/*.go lr735/raw/references.sha256)"
(cd ma2523;run_phase method raw/method.log go test -v -run '^(TestMA2523FlightExact|TestMA2523FlightMethods)$' -benchtime=55ms -count=1 -timeout=90s tmp/*.go)
test "$(grep -c 'MA2523 lane=' ma2523/raw/method.log)" = 48
(cd ma2523;run_phase race raw/race.log go test -race -v -run "^TestMA2523FlightExact$" -count=1 -timeout=55s tmp/*.go)
printf '0\n' >ma2523/run.exit
