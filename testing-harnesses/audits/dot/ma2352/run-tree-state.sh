#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2352/run.exit)" = 0
test "$(git hash-object ma2352/src/zeros3.go)" = 662ae7b5d305388429c2bdd16864a50b2518b3c5
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2352/generate-test.py ma2318/ma2318_test.go ma2352/src/ma2352_test.go
gofmt -w ma2352/src/ma2352_test.go
cd ma2352/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2352_test.go);$GOMAXPROCS"
run_phase state ../raw/tree-state.log go test -short -v -run '^TestMA2352TypedTreeState$' -count=1 -timeout=90s
grep -q '^--- PASS: TestMA2352TypedTreeState' ../raw/tree-state.log
