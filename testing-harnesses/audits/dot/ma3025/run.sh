#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma3025/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3025/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3025/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma3025/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma3025/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma3025/compact_test.go ma3025/src/

cp ma2967/upstream/zeros3.go ma3025/tmp/clean.go
patch --batch --fuzz=0 ma3025/tmp/clean.go <ma3002/sealed-df9293-catalog-scratch.patch
test "$(git hash-object ma3025/tmp/clean.go)" = "$(cat ma3002/raw/engine.blob)"
python3 ma3023/apply.py ma3025/tmp/clean.go ma3025/tmp/per-frame.go
gofmt -w ma3025/tmp/per-frame.go
python3 ma3025/apply.py ma3025/tmp/per-frame.go ma3025/src/zeros3.go
gofmt -w ma3025/src/zeros3.go
cd ma3025/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA3025.*)$' -timeout=820s -count=1
printf '0
' >../run.exit
