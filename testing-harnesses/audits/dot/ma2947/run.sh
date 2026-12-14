#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
# The earlier core-only run can finish before the added dependency holdout.
for attempt in $(seq 1 140); do
 if [[ -s ma2940/raw/byte-proof.txt ]] && [[ "$(grep -c 'MA2940 delta exact signed=24' ma2940/raw/byte-proof.txt)" == 2 ]];then break;fi
 sleep 6
done
test "$(grep -c 'MA2940 delta exact signed=24' ma2940/raw/byte-proof.txt)" = 2
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2947/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2947/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2884/upstream-overlay.sh
test "$(git hash-object ma2884/upstream/zeros3.go)" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2947/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2947/src/$f";fi
done <ma2884/upstream-root.git-blobs
cp ma2947/compact_test.go ma2947/src/
cp ma2884/upstream/zeros3.go ma2947/tmp/reserve.go
patch --batch --fuzz=0 ma2947/tmp/reserve.go <ma2940/sealed-df91-scoped-authority-availability.patch
test "$(git hash-object ma2947/tmp/reserve.go)" = "$(cat ma2940/raw/engine.blob)"
cp ma2947/tmp/reserve.go ma2947/src/zeros3.go
gofmt -w ma2947/src/zeros3.go
cd ma2947/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^TestMA2947ClosureFootprint$' -timeout=820s -count=1
printf '0
' >../run.exit
