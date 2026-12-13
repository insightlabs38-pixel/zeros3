#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2100 9
test "$(cat ma2661/run.exit)" = 0
test "$(git hash-object ma2661/src/zeros3.go)" = db31959829c746ffd8a70ae2d9c7e9ac71b6641b
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2661/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2661_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz"
gofmt -w ma2661/incremental_control_test.go
cp ma2661/incremental_control_test.go ma2661/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2661/src/{zeros3.go,incremental_control_test.go,e2e_test.go,known_count_test.go} "$MA2661_CURL");$GOMAXPROCS"
cd ma2661/src
run_phase comparator ../raw/comparator.log go test -short -v -run '^TestMA2661CompareExistingIncrementalOnWarmRerun$' -count=3 -timeout=120s
run_phase comparator-race ../raw/comparator-race.log go test -race -short -v -run '^TestMA2661CompareExistingIncrementalOnWarmRerun$' -count=1 -timeout=110s
