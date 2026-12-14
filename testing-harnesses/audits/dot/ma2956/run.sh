#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2956/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2956/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2884/upstream-overlay.sh
test "$(git hash-object ma2884/upstream/zeros3.go)" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2956/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2956/src/$f";fi
done <ma2884/upstream-root.git-blobs
cp ma2956/{compact,abrupt}_test.go ma2956/src/
cp ma2884/upstream/zeros3.go ma2956/tmp/reserve.go
patch --batch --fuzz=0 ma2956/tmp/reserve.go <ma2951/sealed-df91-regroup-read-scratch.patch
test "$(git hash-object ma2956/tmp/reserve.go)" = "$(cat ma2951/raw/engine.blob)"
grep -q 'MA2955 abrupt complete signed=96' ma2955/raw/abrupt.log
python3 ma2955/apply.py ma2956/tmp/reserve.go ma2956/tmp/bounded.go
gofmt -w ma2956/tmp/bounded.go
python3 ma2956/apply.py ma2956/tmp/bounded.go ma2956/src/zeros3.go
gofmt -w ma2956/src/zeros3.go
cd ma2956/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go abrupt_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^TestMA2956BoundedRegroup$' -timeout=820s -count=1
run_phase abrupt ../raw/abrupt.log go test -short -v -run '^TestMA2956AbruptRegroup$' -timeout=220s -count=1
printf '0
' >../run.exit
