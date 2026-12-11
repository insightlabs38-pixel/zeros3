#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7374/src"
test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
cp "$base"/{go.mod,*.go} ma1598/src/
python3 ma1598/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1598/tmp"
cp ma1598/ma1598_test.go ma1598/src/
gofmt -w ma1598/src/ma1598_test.go
export MA1598_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1598/src/{zeros3,ma1598_test}.go lr430/inputs/curl-8.14.1.tar.gz lr442/inputs/pingora-0.6.0.tar.gz ma1510/corpus/*.tar.xz)"
cd ma1598/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1598OptionalRunScratch$' -count=1 -timeout=300s
grep -Eq '^--- PASS: TestMA1598OptionalRunScratch' ../raw/focused.log
test "$(grep -c 'MA1598 exact' ../raw/focused.log)" = 20
printf '0\n' >../run.exit
