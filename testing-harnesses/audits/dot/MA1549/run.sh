#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1549/src/
python3 ma1549/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1549/tmp"
cp ma1549/ma1549_test.go ma1549/src/
gofmt -w ma1549/src/ma1549_test.go
export MA1549_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1549/src/{zeros3,ma1549_test}.go)"
cd ma1549/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1549ExactCachedReads$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1549ExactCachedReads' ../raw/focused.log
run_phase paired ../raw/paired.log go test -run '^$' -bench '^BenchmarkMA1549WarmRead$' -benchtime=100ms -count=1 -timeout=120s
test "$(grep -c '^BenchmarkMA1549WarmRead/' ../raw/paired.log)" = 18
printf '0\n' >../run.exit
