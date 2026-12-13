#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2540/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2527/src/zeros3.go)" = a59582f6b3b7ef0dcf1209542c705f9ea1554913
(cd lr735;sha256sum -c raw/references.sha256)
python3 ma2540/extract.py ma2527/src/zeros3.go ma2540/tmp/types.go
cp ma2540/digest_test.go ma2540/tmp/
ls lr735/tmp/curl-8.24.0*refs 
export MA2540_REFS="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2540/tmp/*.go lr735/raw/references.sha256)"
(cd ma2540;run_phase method raw/method.log go test -v -run '^TestMA2540DigestExact$' -benchtime=55ms -count=1 -timeout=90s tmp/*.go)
test "$(grep -c 'MA2540 lane=' ma2540/raw/method.log)" = 48
printf '0\n' >ma2540/run.exit
