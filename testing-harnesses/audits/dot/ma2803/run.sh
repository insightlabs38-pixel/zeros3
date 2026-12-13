#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test ! -f ma2803/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
o=ma2667/stage/baseline.go
test "$(git hash-object "$o")" = fdb3c553890488ad1c9da2f38c94a96513e60944
python3 ma2803/extract.py "$o" ma2803/tmp/gates.go
cp ma2803/gates_test.go ma2803/tmp/
gofmt -w ma2803/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$o" ma2803/tmp/*.go)"
(cd ma2803/tmp;run_phase race ../raw/race.log go test -race -v -run '^TestMA2803Wake$' -count=1 -timeout=100s gates.go gates_test.go)
exec 9>native-stage-0329.lock;flock -w 3600 9
(cd ma2803/tmp;run_phase timed ../raw/timed.log go test -v -run '^TestMA2803Paired$' -count=1 -timeout=100s gates.go gates_test.go)
printf '0\n' >ma2803/run.exit
