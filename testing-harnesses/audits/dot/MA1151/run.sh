#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1129/run.exit)" = 0
test "$(cat ma1142/run.exit)" = 0
test "$(cat lr426/run.exit)" = 0
test "$(cat lr428/run.exit)" = 0
test "$(cat lr429/run.exit)" = 0
test "$(cat lr431/run.exit)" = 0
test "$(cat ma1148/run.exit)" = 0
test "$(cat ma1149/run.exit)" = 0
sha256sum -c ma1149/raw/input-pins.txt
base="$PWD/recovery-df67/src"
cp "$base"/{go.mod,*.go} ma1151/src/
cp ma1129/src/ma1127_helpers_test.go ma1151/src/
python3 ma1151/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1151/tmp"
gofmt -w ma1151/src/{zeros3,ma1151_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1151/src/{zeros3,ma1151_test,ma1127_helpers_test}.go);$(sha256sum ma863/data/*.parquet ma866/data/*.sst ma1095/fixture/v2-brotli.parquet ma1149/inputs/*.sst)"
cd ma1151/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1151(ExactTrailerModes|SSTTrailerCache)$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1151SSTTrailerCache ' ../raw/focused.log
printf '0\n' >../run.exit
