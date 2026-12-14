#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2862/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2862/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
base=ma2667/stage/baseline.go
test "$(git hash-object "$base")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2862/src/;done
cp ma2862/sweep_test.go ma2777/archive_locator_test.go ma2862/src/
python3 ma2854/generate.py "$base" ma2862/tmp/ordinal.go
python3 ma2857/generate.py ma2862/tmp/ordinal.go ma2862/tmp/fence.go
python3 ma2862/generate.py ma2862/tmp/fence.go ma2862/src/zeros3.go
gofmt -w ma2862/src/zeros3.go
cd ma2862/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go sweep_test.go archive_locator_test.go);$GOMAXPROCS"
run_phase sweep ../raw/sweep.log go test -short -v -run '^TestMA2862NativeSweep$' -timeout=260s -count=1
printf '0\n' >../run.exit
