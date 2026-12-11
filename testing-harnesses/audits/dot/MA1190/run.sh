#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1190/src/
cp ma1190/receipt_test.go ma1190/src/ma1190_test.go
test "$(cat ma1181/run.exit)" = 0
test "$(cat ma1188/run.exit)" = 0
python3 ma1190/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1190/tmp"
gofmt -w ma1190/src/ma1190_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1190/src/{zeros3,ma1190_test}.go)"
cd ma1190/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1190VerifyWorkspace$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1190VerifyWorkspace ' ../raw/focused.log
printf '0\n' >../run.exit
