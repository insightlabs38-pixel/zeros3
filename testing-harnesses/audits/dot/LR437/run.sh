#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat lr436/run.exit)" = 0
test "$(cat lr430/run.exit)" = 0
sha256sum -c lr430/raw/archives.sha256
cp "$base"/{go.mod,*.go} lr437/src/
python3 lr437/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr437/tmp"
gofmt -w lr437/src/lr437_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr437/src/{zeros3,lr437_test}.go)"
cd lr437/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR437RepackProbeLayout$' -count=1 -timeout=240s
grep -q '^--- PASS: TestLR437RepackProbeLayout ' ../raw/focused.log
printf '0\n' >../run.exit
