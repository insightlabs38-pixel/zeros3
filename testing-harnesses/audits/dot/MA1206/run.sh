#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1206/src/
cp ma1206/receipt_test.go ma1206/src/ma1206_test.go
python3 ma1206/generate.py
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
test "$(cat ma1196/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1206/tmp"
gofmt -w ma1206/src/ma1206_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1206/src/{zeros3,ma1206_test}.go)"
cd ma1206/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1206BoundedPrefetch$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1206BoundedPrefetch ' ../raw/focused.log
printf '0\n' >../run.exit
