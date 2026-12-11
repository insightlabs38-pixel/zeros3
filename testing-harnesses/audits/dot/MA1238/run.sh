#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1238/src/
cp ma1231/receipt_test.go ma1238/src/ma1231_test.go
cp ma1238/receipt_test.go ma1238/src/ma1238_test.go
python3 ma1238/generate.py
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1238/tmp"
gofmt -w ma1238/src/ma1238_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1238/src/{zeros3,ma1231_test,ma1238_test}.go)"
cd ma1238/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1238MixedScanPeer$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1238MixedScanPeer ' ../raw/focused.log
printf '0\n' >../run.exit
