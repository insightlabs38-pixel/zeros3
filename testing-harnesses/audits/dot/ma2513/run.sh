#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2513/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735;sha256sum -c raw/references.sha256)
python3 ma2513/extract.py ma2508/tmp/base/zeros3.go ma2513/tmp/stock.go
export MA2513_REFS="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
cp ma2513/method_test.go ma2513/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2513/tmp/*.go "$MA2513_REFS")"
(cd ma2513;run_phase methods raw/methods.log go test -v -run '^TestMA2513WindowSets$' -benchtime=50ms -count=1 -timeout=75s tmp/*.go)
test "$(grep -c 'MA2513 lane=' ma2513/raw/methods.log)" = 108
printf '0\n' >ma2513/run.exit
