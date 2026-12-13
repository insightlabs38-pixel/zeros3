#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2565/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2565/generate.py "$base" ma2565/tmp/probe.go
cp ma2565/fills_test.go ma2565/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2565/tmp/*.go)"
(cd ma2565;run_phase focus raw/focus.log go test -v -run '^TestMA2565EpochWaits$' -count=3 -timeout=35s tmp/*.go)
(cd ma2565;run_phase race raw/race.log go test -race -v -run '^TestMA2565EpochWaits$' -count=2 -timeout=55s tmp/*.go)
printf '0\n' >ma2565/run.exit
