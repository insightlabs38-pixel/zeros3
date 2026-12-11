#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1155/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1157/src/
cp ma1157/receipt_test.go ma1157/src/ma1157_test.go
python3 ma1157/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1157/tmp"
gofmt -w ma1157/src/{zeros3,ma1157_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1157/src/{zeros3,ma1157_test}.go)"
cd ma1157/src
pat='^Test(MA1157LegacyJSONReopen|DF69JSONDecodeEquivalence)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=180s
grep -q '^--- PASS: TestMA1157LegacyJSONReopen ' ../raw/focused.log
printf '0\n' >../run.exit
