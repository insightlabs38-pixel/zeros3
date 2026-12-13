#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2751/run.exit || exit 0
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOFLAGS="-p=1 -buildvcs=false"
python3 ma2751/extract.py "$owner" ma2751/src/original.go
cp ma2751/{single_seal.go,seal_test.go} ma2751/src/
printf 'module sealbench\ngo 1.27.0\n' >ma2751/src/go.mod
gofmt -w ma2751/src/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2751/src/*.go);$GOMAXPROCS"
cd ma2751/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2751ExactSealBytes$' -count=1 -timeout=60s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA2751Seal$' -benchmem -benchtime=120ms -count=6 -timeout=95s
printf '0\n' >../run.exit
