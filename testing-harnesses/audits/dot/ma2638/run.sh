#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2638/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
export MA2638_curl="$PWD/lr735/fixture/curl-8.24.0.tar.gz"
export MA2638_cmake="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export MA2638_cmake_expanded="$PWD/ma2638/tmp/cmake.tar"
if [[ ! -s "$MA2638_cmake_expanded" ]]; then
 gzip -dc "$MA2638_cmake" >"$MA2638_cmake_expanded.part"
 mv "$MA2638_cmake_expanded.part" "$MA2638_cmake_expanded"
fi
cp ma2638/spool_test.go ma2638/tmp/
gofmt -w ma2638/tmp/spool_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2638/tmp/spool_test.go "$MA2638_curl" "$MA2638_cmake" "$MA2638_cmake_expanded");$GOMAXPROCS"
run_phase capture ma2638/raw/capture.log go test -v -run '^TestMA2638PlainFallbackCapture$' -count=1 -timeout=180s ma2638/tmp/spool_test.go
test "$(grep -c 'MA2638 case=' ma2638/raw/capture.log)" = 63
printf '0\n' >ma2638/run.exit
