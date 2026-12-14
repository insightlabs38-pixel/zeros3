#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr870/run.exit || exit 0
. ./run-tools/run_phase.sh
sha256sum -c lr868/archive-inputs.sha256
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" LR870_FIXTURES="$r"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr870/native_test.go lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase native lr870/raw/native.log go test -short -v -run '^TestLR870KeyArena$' -count=1 -timeout=240s lr870/native_test.go
test "$(grep -c 'LR870 exact dataset=' lr870/raw/native.log)" = 4
test "$(grep -c 'LR870_LANE' lr870/raw/native.log)" = 96
printf '0\n' >lr870/run.exit
