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
cp "$base"/{go.mod,*.go} ma1583/src/
python3 ma1583/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1583/tmp"
cp ma1583/ma1583_test.go ma1583/src/
gofmt -w ma1583/src/ma1583_test.go
export MA1583_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1583/src/{zeros3,ma1583_test}.go lr442/inputs/libpng-1.6.51.tar.gz lr442/inputs/jq-1.8.1.tar.gz ma1510/corpus/*.tar.xz)"
cd ma1583/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1583Journal(PrefixAllReuse|CursorValidHistory)$' -count=1 -timeout=300s
grep -Eq '^--- PASS: TestMA1583Journal(PrefixAllReuse|CursorValidHistory)' ../raw/focused.log
test "$(grep -c 'MA1583 .* exact' ../raw/focused.log)" = 50
printf '0\n' >../run.exit
