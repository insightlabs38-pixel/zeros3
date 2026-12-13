#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2655/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
export MA2655_REFS="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
python3 ma2636/extract.py ma2646/src/zeros3.go ma2655/tmp/types.go
cp ma2655/budget_test.go ma2655/tmp/
gofmt -w ma2655/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2655/tmp/*.go "$MA2655_REFS");$GOMAXPROCS"
run_phase model ma2655/raw/model.log go test -v -run '^TestMA2655CommitSizingNeverUnderstatesCanonicalEncoding$' -count=1 -timeout=180s ma2655/tmp/*.go
test "$(grep -c 'MA2655 n=' ma2655/raw/model.log)" = 90
printf '0\n' >ma2655/run.exit
