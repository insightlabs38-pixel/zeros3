#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2994/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2994/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2994/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2994/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma2994/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma2994/compact_test.go ma2994/src/

python3 ma2985/apply.py ma2967/upstream/zeros3.go ma2994/tmp/first.go
python3 ma2986/clean.py ma2994/tmp/first.go ma2994/tmp/ordinals.go
gofmt -w ma2994/tmp/ordinals.go
python3 ma2990/apply.py ma2994/tmp/ordinals.go ma2994/tmp/order.go
gofmt -w ma2994/tmp/order.go
python3 ma2991/apply.py ma2994/tmp/order.go ma2994/tmp/guard.go
gofmt -w ma2994/tmp/guard.go
python3 ma2992/apply.py ma2994/tmp/guard.go ma2994/tmp/threshold.go
gofmt -w ma2994/tmp/threshold.go
python3 ma2994/apply.py ma2994/tmp/threshold.go ma2994/src/zeros3.go
gofmt -w ma2994/src/zeros3.go
cd ma2994/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA2994MixedServing)$' -timeout=820s -count=1
printf '0
' >../run.exit
