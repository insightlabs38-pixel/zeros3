#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3130/run.exit || exit 0
test "$(cat ma3121/run.exit)" = 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 ma3130/generate.py ma3121/upstream/zeros3.go ma3130/tmp/forecast.go
cp ma3130/forecast_test.go ma3130/tmp/
cd ma3130/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum forecast{,_test}.go);$GOMAXPROCS"
run_phase exact ../raw/exact.log go test forecast.go forecast_test.go -v -run '^TestMA3130OrderedPackForecast$' -count=1
grep -q 'MA3130 exact native ordered packing cases=774' ../raw/exact.log
printf '0\n' >../run.exit
