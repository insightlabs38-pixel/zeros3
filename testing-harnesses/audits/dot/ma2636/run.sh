#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2636/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2636/extract.py "$base" ma2636/tmp/types.go
cp ma2636/encoding_test.go ma2636/tmp/
gofmt -w ma2636/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2636/tmp/*.go);$GOMAXPROCS"
export MA2636_cmake="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs" MA2636_curl="$PWD/lr735/tmp/curl-8.24.0-gzip.refs"
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$MA2636_cmake" "$MA2636_curl")"
run_phase plans ma2636/raw/plans.log go test -v -run '^TestMA2636CommitSerialization$' -count=1 -timeout=180s ma2636/tmp/*.go
test "$(grep -c 'MA2636 family=' ma2636/raw/plans.log)" = 210
printf '0\n' >ma2636/run.exit
