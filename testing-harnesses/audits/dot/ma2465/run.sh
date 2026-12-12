#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2465/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df87-16a1be9/zeros3.go
test "$(git hash-object "$base")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 lr736/generate.py "$base" ma2465/tmp/planner.go
python3 ma2465/generate.py ma2465/tmp/planner.go
cp ma2465/once_test.go ma2465/tmp/once_test.go
cd ma2465
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/{planner.go,once_test.go});$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestMA2465OnceExact$' -count=1 -timeout=90s tmp/planner.go tmp/once_test.go
run_phase bench raw/bench.log go test -v -benchtime=90ms -run '^TestMA2465Method$' -count=1 -timeout=90s tmp/planner.go tmp/once_test.go
test "$(grep -c 'MA2465 row' raw/bench.log)" = 72
printf '0\n' >run.exit
