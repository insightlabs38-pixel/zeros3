#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1140/run.exit)" = 0
test "$(cat ma1139/run.exit)" = 0
base="$PWD/recovery-df67/src"
cp "$base"/{go.mod,*.go} ma1141/src/
python3 ma1141/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1141/tmp"
gofmt -w ma1141/src/{zeros3,ma1141_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1141/src/{zeros3,ma1141_test}.go)"
cd ma1141/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1141SingleOpenReplay$' -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1141SingleOpenReplay$' -count=1 -timeout=180s
grep -q '^--- PASS: TestMA1141SingleOpenReplay ' ../raw/focused.log
grep -q '^--- PASS: TestMA1141SingleOpenReplay ' ../raw/race.log
printf '0\n' >../run.exit
