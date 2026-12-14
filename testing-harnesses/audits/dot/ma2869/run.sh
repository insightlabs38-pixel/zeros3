#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2869/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2869/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
base=ma2667/stage/baseline.go
test "$(git hash-object "$base")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2869/src/;done
cp ma2869/natural_test.go ma2777/archive_locator_test.go ma2869/src/
python3 ma2854/generate.py "$base" ma2869/tmp/ordinal.go
python3 ma2857/generate.py ma2869/tmp/ordinal.go ma2869/tmp/fence.go
python3 ma2864/clean.py "$base" ma2869/tmp/fence.go ma2869/tmp/clean.go
python3 ma2869/apply.py ma2869/tmp/clean.go ma2869/src/zeros3.go
gofmt -w ma2869/src/zeros3.go
cd ma2869/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go natural_test.go archive_locator_test.go);$GOMAXPROCS"
run_phase natural ../raw/natural.log go test -short -v -run '^TestMA2869AppliedReopen$' -timeout=360s -count=1
printf '0\n' >../run.exit
