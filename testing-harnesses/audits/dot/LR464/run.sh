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
(cd lr464; sha256sum -c corpus.sha256)
cp "$base"/{go.mod,*.go} lr464/src/
export LR464_CORPUS="$PWD/lr464/corpus" LR464_TRACE="$PWD/lr464/raw/trace"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr464/tmp"
gofmt -w lr464/src/lr464_trace_linux_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr464/src/{zeros3,lr464_trace_linux_test}.go)"
cd lr464/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR464RealRetentionGeometry$' -count=1 -timeout=300s
grep -q '^--- PASS: TestLR464RealRetentionGeometry ' ../raw/focused.log
printf '0\n' >../run.exit
