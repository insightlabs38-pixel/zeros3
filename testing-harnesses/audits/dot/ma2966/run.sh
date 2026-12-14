#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2966/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2966/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2884/upstream-overlay.sh
test "$(git hash-object ma2884/upstream/zeros3.go)" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2966/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2966/src/$f";fi
done <ma2884/upstream-root.git-blobs
cp ma2966/compact_test.go ma2966/src/
cp ma2884/upstream/zeros3.go ma2966/tmp/reserve.go
patch --batch --fuzz=0 ma2966/tmp/reserve.go <ma2951/sealed-df91-regroup-read-scratch.patch
test "$(git hash-object ma2966/tmp/reserve.go)" = "$(cat ma2951/raw/engine.blob)"
test -s ma2965/raw/build-artifacts.txt
grep -q 'MA2941 complete signed=72' ma2965/raw/byte-proof.txt
python3 ma2955/apply.py ma2966/tmp/reserve.go ma2966/tmp/bounded.go
gofmt -w ma2966/tmp/bounded.go
python3 ma2956/apply.py ma2966/tmp/bounded.go ma2966/tmp/direct.go
gofmt -w ma2966/tmp/direct.go
python3 ma2959/apply.py ma2966/tmp/direct.go ma2966/tmp/validated.go
gofmt -w ma2966/tmp/validated.go
python3 ma2961/apply.py ma2966/tmp/validated.go ma2966/src/zeros3.go
gofmt -w ma2966/src/zeros3.go
cd ma2966/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^TestMA2966BoundedRegroup$' -timeout=820s -count=1
printf '0
' >../run.exit
