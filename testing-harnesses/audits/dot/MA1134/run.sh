#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
cp "$base"/{go.mod,*.go} ma1134/src/
cp ma1134/receipt_test.go ma1134/src/ma1134_test.go
python3 ma1134/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1134/tmp"
gofmt -w ma1134/src/{zeros3,ma1134_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1134/src/{zeros3,ma1134_test}.go)"
cd ma1134/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1134VirtualOffsets$' -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1134VirtualOffsets$' -count=1 -timeout=160s
grep -q '^--- PASS: TestMA1134VirtualOffsets ' ../raw/focused.log
grep -q '^--- PASS: TestMA1134VirtualOffsets ' ../raw/race.log
printf '0\n' >../run.exit
