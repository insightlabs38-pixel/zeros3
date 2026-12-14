#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma3036/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3036/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3036/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma3036/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma3036/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma3036/compact_test.go ma3036/src/

cp ma2967/upstream/zeros3.go ma3036/tmp/portfolio.go
patch --batch --fuzz=0 ma3036/tmp/portfolio.go <ma3021/sealed-df9293-portfolio-with-client-diff-sparse-delta.patch
test "$(git hash-object ma3036/tmp/portfolio.go)" = "$(cat ma3021/raw/engine.blob)"
python3 ma3031/apply.py ma3036/tmp/portfolio.go ma3036/tmp/reader.go
gofmt -w ma3036/tmp/reader.go
python3 ma3034/apply.py ma3036/tmp/reader.go ma3036/src/zeros3.go
gofmt -w ma3036/src/zeros3.go
cd ma3036/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA3036.*)$' -timeout=820s -count=1
grep -q 'MA3036 exact repeat import reports=120' ../raw/compact.log
printf '0
' >../run.exit
