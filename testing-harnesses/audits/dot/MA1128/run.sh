#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
test "$(cat ma1125/run.exit)" = 0
test "$(cat ma1127/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1128/src/
cp ma1127/receipt_test.go ma1128/src/ma1127_helpers_test.go
cp ma1128/receipt_test.go ma1128/src/ma1128_test.go
python3 ma1128/generate.py >ma1128/raw/rebase.log 2>&1
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1128/tmp"
gofmt -w ma1128/src/{zeros3,ma1128_test,ma1127_helpers_test}.go
sha256sum -c ma1125/raw/input-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1128/src/{zeros3,ma1128_test,ma1127_helpers_test}.go ma1125/raw/input-pins.txt)"
cd ma1128/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1128SharedRootPressure$' -count=1 -timeout=185s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1128SharedRootPressure$' -count=1 -timeout=220s
grep -q '^--- PASS: TestMA1128SharedRootPressure ' ../raw/focused.log
grep -q '^--- PASS: TestMA1128SharedRootPressure ' ../raw/race.log
printf '0\n' >../run.exit
