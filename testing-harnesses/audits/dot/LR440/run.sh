#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} lr440/src/
cp lr440/receipt_test.go lr440/src/lr440_test.go
sha256sum -c ma1171/raw/archives.sha256
sha256sum -c lr430/raw/archives.sha256
python3 lr440/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr440/tmp"
gofmt -w lr440/src/lr440_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr440/src/{zeros3,lr440_test}.go)"
cd lr440/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR440PresetSize$' -count=1 -timeout=240s
grep -q '^--- PASS: TestLR440PresetSize ' ../raw/focused.log
printf '0\n' >../run.exit
