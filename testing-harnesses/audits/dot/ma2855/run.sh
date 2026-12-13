#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2855/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2855/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
export MA2855_FIXTURE="$r/ma2777/tmp/archive-fixture"
sha256sum -c ma2777/raw/archive-input.sha256
(cd "$MA2855_FIXTURE"; grep "  packs/" "$r/ma2777/raw/input-archive-store.sha256" | sha256sum -c)
base=ma2667/stage/baseline.go
test "$(git hash-object "$base")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2855/src/;done
cp ma2855/empty_test.go ma2777/archive_locator_test.go ma2855/src/
python3 ma2855/generate.py "$base" ma2855/src/zeros3.go
gofmt -w ma2855/src/zeros3.go
cd ma2855/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go empty_test.go archive_locator_test.go);$GOMAXPROCS"
run_phase empty ../raw/empty.log go test -short -v -run '^TestMA2855EmptyNativeLoad$' -timeout=260s -count=1
printf '0\n' >../run.exit
