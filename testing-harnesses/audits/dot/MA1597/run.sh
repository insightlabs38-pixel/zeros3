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
cp "$base"/{go.mod,*.go} ma1597/src/
python3 ma1597/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1597/tmp"
cp ma1597/ma1597_test.go ma1597/src/
gofmt -w ma1597/src/ma1597_test.go
export MA1597_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1597/src/{zeros3,ma1597_test}.go ma1510/corpus/git-2.51.3.tar.xz ma1510/corpus/ffmpeg-7.1.6.tar.xz ma1510/corpus/*.tar.xz)"
cd ma1597/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1597InlineRunScratch$' -count=1 -timeout=300s
grep -Eq '^--- PASS: TestMA1597InlineRunScratch' ../raw/focused.log
test "$(grep -c 'MA1597 exact' ../raw/focused.log)" = 15
printf '0\n' >../run.exit
