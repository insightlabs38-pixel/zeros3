#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1148/run.exit)" = 0
sha256sum -c ma1149/raw/input-pins.txt
cp recovery-df67/src/{go.mod,*.go} ma1149/src/
cp ma1148/src/{zeros3,ma1148_test,ma1127_helpers_test}.go ma1149/src/
cp ma1149/holdout_test.go.txt ma1149/src/ma1149_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1149/tmp"
gofmt -w ma1149/src/ma1149_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1149/src/{zeros3,ma1148_test,ma1149_test,ma1127_helpers_test}.go);$(cat ma1149/raw/input-pins.txt)"
cd ma1149/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1149FlushTrailerHoldout$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1149FlushTrailerHoldout$' -count=1 -timeout=200s
grep -q '^--- PASS: TestMA1149FlushTrailerHoldout ' ../raw/focused.log
grep -q '^--- PASS: TestMA1149FlushTrailerHoldout ' ../raw/race.log
printf '0\n' >../run.exit
