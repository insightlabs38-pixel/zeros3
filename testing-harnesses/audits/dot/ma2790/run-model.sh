#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
python3 ma2790/generate.py "$owner" ma2790/tmp/cursor.go cursor
python3 ma2790/generate.py "$owner" ma2790/tmp/uniform.go uniform
python3 ma2790/extract.py ma2790/tmp/core.go "$owner" ma2790/tmp/{cursor,uniform}.go
cp ma2790/measure_test.go ma2790/tmp/
export PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOCACHE="$d/cache" GOFLAGS=-p=1 GOMAXPROCS=2
(cd ma2790/tmp;gofmt -w core.go measure_test.go;go test -v -timeout=90s -run '^TestModelExact$' core.go measure_test.go) >ma2790/raw/exact.log 2>&1
grep -q 'valid synthetic reads 21000' ma2790/raw/exact.log
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$owner" ma2790/tmp/{core.go,measure_test.go})"
(cd ma2790/tmp;run_phase paired ../raw/paired.log go test -v -timeout=180s -run '^TestModelPaired$' core.go measure_test.go)
printf '0\n' >ma2790/run.exit
