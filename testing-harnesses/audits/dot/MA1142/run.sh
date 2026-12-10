#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1139/run.exit)" = 0
test "$(cat ma1141/run.exit)" = 0
base="$PWD/recovery-df67/src"
cp "$base"/{go.mod,*.go} ma1142/src/
python3 ma1142/generate.py
cp ma1142/receipt_test.go ma1142/src/ma1142_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1142/tmp"
gofmt -w ma1142/src/{zeros3,ma1142_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1142/src/{zeros3,ma1142_test}.go)"
cd ma1142/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1142ColdSignedRootFanout$' -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1142ColdSignedRootFanout$' -count=1 -timeout=180s
grep -q '^--- PASS: TestMA1142ColdSignedRootFanout ' ../raw/focused.log
grep -q '^--- PASS: TestMA1142ColdSignedRootFanout ' ../raw/race.log
printf '0\n' >../run.exit
