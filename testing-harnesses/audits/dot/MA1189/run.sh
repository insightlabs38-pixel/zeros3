#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1189/src/
cp ma1189/receipt_test.go ma1189/src/ma1189_test.go
python3 ma1189/generate.py
sha256sum -c lr430/raw/archives.sha256
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1189/tmp"
gofmt -w ma1189/src/ma1189_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1189/src/{zeros3,ma1189_test}.go)"
cd ma1189/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1189PeerAdmission$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1189PeerAdmission ' ../raw/focused.log
printf '0\n' >../run.exit
