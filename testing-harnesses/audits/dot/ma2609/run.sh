#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2609/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2609/generate.py "$base" ma2609/tmp/planner.go micro
cp ma2609/retention_test.go ma2609/tmp/
gofmt -w ma2609/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2609/tmp/*.go);$GOMAXPROCS"
run_phase plans ma2609/raw/plans.log go test -v -run '^TestMA2609' -count=1 -timeout=180s ma2609/tmp/*.go
test "$(grep -c 'MA2609 shape=' ma2609/raw/plans.log)" = 108
printf '0\n' >ma2609/run.exit
