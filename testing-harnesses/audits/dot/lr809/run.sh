#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f lr809/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr809/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
base=ma2667/stage/baseline.go
test "$(git hash-object "$base")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" lr809/src/;done
cp lr809/buckets_test.go ma2777/archive_locator_test.go lr809/src/
rm -f lr809/src/zeros3.go
cp "$base" lr809/src/zeros3.go
export LR809_SMALL="$r/ma2777/tmp/archive-fixture"
(cd "$LR809_SMALL"; grep "  locator/" "$r/ma2777/raw/input-archive-store.sha256" | sha256sum -c)
gofmt -w lr809/src/buckets_test.go
cd lr809/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go buckets_test.go archive_locator_test.go);$GOMAXPROCS"
run_phase buckets ../raw/buckets.log go test -short -v -run '^TestLR809BucketBoundaries$' -timeout=360s -count=1
printf '0\n' >../run.exit
