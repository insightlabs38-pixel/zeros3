#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1129/run.exit)" = 0
test "$(cat ma1142/run.exit)" = 0
test "$(cat lr426/run.exit)" = 0
base="$PWD/recovery-df67/src"
cp "$base"/{go.mod,*.go} lr428/src/
cp ma1129/src/ma1127_helpers_test.go lr428/src/
python3 lr428/generate.py
cp lr426/src/zeros3.go lr428/src/
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr428/tmp"
gofmt -w lr428/src/{zeros3,lr428_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr428/src/{zeros3,lr428_test,ma1127_helpers_test}.go);$(sha256sum ma863/data/*.parquet ma866/data/*.sst ma1095/fixture/v2-brotli.parquet)"
cd lr428/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR428NoEligibleReplay$' -count=1 -timeout=180s
grep -q '^--- PASS: TestLR428NoEligibleReplay ' ../raw/focused.log
printf '0\n' >../run.exit
