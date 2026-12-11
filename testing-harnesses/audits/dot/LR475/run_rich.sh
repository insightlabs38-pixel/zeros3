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
cp "$base"/{go.mod,*.go} lr475/src/
test "$(cat lr473/run.exit)" = 0
cp lr473/src/zeros3.go lr475/src/zeros3.go
test "$(cat lr474/run.exit)" = 0
cp lr474/src/lr474_batched_read_linux_test.go lr475/src/lr474_batched_read_linux_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr475/tmp"
gofmt -w lr475/src/lr475_churn_linux_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr475/src/{zeros3,lr475_churn_linux_test,lr474_batched_read_linux_test}.go)"
cd lr475/src
run_phase rich ../raw/rich.log go test -short -v -run '^TestLR475Churn$/^rich=true$' -count=1 -timeout=300s
grep -q '^--- PASS: TestLR475Churn ' ../raw/rich.log
printf '0\n' >../rich.exit
