#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
cp "$base"/{go.mod,*.go} ma1135/src/
cp ma1135/receipt_test.go ma1135/src/ma1135_test.go
test "$(cat ma1134/run.exit)" = 0
cp ma1134/src/zeros3.go ma1135/src/zeros3.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1135/tmp"
gofmt -w ma1135/src/{zeros3,ma1135_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1135/src/{zeros3,ma1135_test}.go)"
cd ma1135/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1135SignedVariableVirtualOffsets$' -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1135SignedVariableVirtualOffsets$' -count=1 -timeout=160s
grep -q '^--- PASS: TestMA1135SignedVariableVirtualOffsets ' ../raw/focused.log
grep -q '^--- PASS: TestMA1135SignedVariableVirtualOffsets ' ../raw/race.log
printf '0\n' >../run.exit
