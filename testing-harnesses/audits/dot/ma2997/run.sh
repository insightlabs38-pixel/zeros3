#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2997/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2997/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2997/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2997/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma2997/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma2997/compact_test.go ma2997/src/

python3 ma2985/apply.py ma2967/upstream/zeros3.go ma2997/tmp/first.go
python3 ma2986/clean.py ma2997/tmp/first.go ma2997/tmp/ordinals.go
gofmt -w ma2997/tmp/ordinals.go
python3 ma2996/apply.py ma2997/tmp/ordinals.go ma2997/tmp/direct.go
gofmt -w ma2997/tmp/direct.go
python3 ma2997/apply.py ma2997/tmp/direct.go ma2997/src/zeros3.go
gofmt -w ma2997/src/zeros3.go
cd ma2997/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA2997.*)$' -timeout=820s -count=1
printf '0
' >../run.exit
