#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1317-large/src/
test "$(cat ma1232/run.exit)" = 0
cp ma1232/receipt_test.go ma1317-large/src/ma1232_test.go

test "$(cat ma1317/run.exit)" = 0
cp ma1317/src/zeros3.go ma1317-large/src/zeros3.go
python3 ma1317-large/generate.py
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1317-large/tmp"
gofmt -w ma1317-large/src/{zeros3,ma1317_large_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1317-large/src/{zeros3,ma1232_test,ma1317_large_test}.go)"
cd ma1317-large/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1317ReuseProductionFrame$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1317ReuseProductionFrame ' ../raw/focused.log
printf '0\n' >../run.exit
