#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2653/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
export MA2648_cmake5="$PWD/lr735/tmp/cmake-4.3.5-gzip.refs"
export MA2648_cmake6="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
export MA2648_curl23="$PWD/lr735/tmp/curl-8.23.0-gzip.refs"
export MA2648_curl24="$PWD/lr735/tmp/curl-8.24.0-gzip.refs"
cp ma2648/roster_test.go ma2653/prefix.go ma2653/prefix_test.go ma2653/tmp/
gofmt -w ma2653/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2653/tmp/*.go "$MA2648_cmake5" "$MA2648_cmake6" "$MA2648_curl23" "$MA2648_curl24");$GOMAXPROCS"
run_phase model ma2653/raw/model.log go test -v -run '^TestMA2653ExactPrefixFromLocalControlJSON$' -count=1 -timeout=180s ma2653/tmp/*.go
test "$(grep -c 'MA2653 rep=' ma2653/raw/model.log)" = 18
printf '0\n' >ma2653/run.exit
