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
cp "$base"/{go.mod,*.go} ma1555/src/
python3 ma1555/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1555/tmp"
cp ma1555/ma1555_test.go ma1555/src/
gofmt -w ma1555/src/ma1555_test.go
export MA1555_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1555/src/{zeros3,ma1555_test}.go)"
cd ma1555/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1555ExactColdRuns$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1555ExactColdRuns' ../raw/focused.log
run_phase paired ../raw/paired.log go test -run '^$' -bench '^BenchmarkMA1555SingleColdRun$' -benchtime=100ms -count=1 -timeout=120s
test "$(grep -c '^BenchmarkMA1555SingleColdRun/' ../raw/paired.log)" = 18
printf '0\n' >../run.exit
