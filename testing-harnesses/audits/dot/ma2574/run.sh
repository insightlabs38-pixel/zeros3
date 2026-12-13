#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2574/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2570/src-df88/zeros3.go
test "$(git hash-object "$base")" = 9ef84a7b3e0ca25f9eb5aa320801fe421fd05a52
python3 ma2574/generate.py "$base" ma2574/tmp/fills.go
cp ma2574/epoch_test.go ma2574/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2574/tmp/*.go)"
(cd ma2574;run_phase focus raw/focus.log go test -v -run '^TestMA2574MixedDrainObservers$' -count=3 -timeout=35s tmp/*.go)
(cd ma2574;run_phase race raw/race.log go test -race -v -run '^TestMA2574MixedDrainObservers$' -count=2 -timeout=55s tmp/*.go)
printf '0\n' >ma2574/run.exit
