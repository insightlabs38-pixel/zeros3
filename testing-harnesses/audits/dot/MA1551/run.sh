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
cp "$base"/{go.mod,*.go} ma1551/src/
python3 ma1551/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1551/tmp"
cp ma1551/ma1551_test.go ma1551/src/
gofmt -w ma1551/src/ma1551_test.go
export MA1551_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1551/src/{zeros3,ma1551_test}.go lr430/inputs/nginx-1.28.0.tar.gz)"
cd ma1551/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1551ExactRemotePrefetchPlan$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1551ExactRemotePrefetchPlan' ../raw/focused.log
test "$(grep -c 'MA1551 exact' ../raw/focused.log)" = 64
printf '0\n' >../run.exit
