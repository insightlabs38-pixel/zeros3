#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1159/run.exit)" = 0
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} lr435/src/
cp ma1159/src/{zeros3,ma1159_test}.go lr435/src/
cp lr435/receipt_test.go lr435/src/lr435_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr435/tmp"
gofmt -w lr435/src/lr435_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr435/src/{zeros3,ma1159_test,lr435_test}.go)"
cd lr435/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR435FeedbackUnderPressure$' -count=1 -timeout=240s
grep -q '^--- PASS: TestLR435FeedbackUnderPressure ' ../raw/focused.log
printf '0\n' >../run.exit
