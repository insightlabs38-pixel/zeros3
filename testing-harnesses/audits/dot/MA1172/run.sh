#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1172/src/
cp ma1172/receipt_test.go ma1172/src/ma1172_test.go
sha256sum -c ma1171/raw/archives.sha256
sha256sum -c lr430/raw/archives.sha256
python3 ma1172/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1172/tmp"
gofmt -w ma1172/src/ma1172_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1172/src/{zeros3,ma1172_test}.go)"
cd ma1172/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1172CoverScratch$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1172CoverScratch ' ../raw/focused.log
printf '0\n' >../run.exit
