#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1335/src/
test "$(cat ma1232/run.exit)" = 0
cp ma1232/receipt_test.go ma1335/src/ma1232_test.go

test "$(cat ma1332/run.exit)" = 0
cp ma1332/src/zeros3.go ma1335/src/zeros3.go
python3 ma1335/generate.py
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1335/tmp"
gofmt -w ma1335/src/{zeros3,ma1335_test,ma1335_trial_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1335/src/{zeros3,ma1232_test,ma1335_test,ma1335_trial_test}.go)"
cd ma1335/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1335CompactDurablePrune$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1335CompactDurablePrune ' ../raw/focused.log
printf '0\n' >../run.exit
