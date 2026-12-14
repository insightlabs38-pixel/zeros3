#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma3058/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3058/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
export MA3058_ARCHIVES="$r/lr735/fixture"
sha256sum -c ma3058/raw/holdout.sha256
bash ma3044/upstream-overlay.sh
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3058/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma3058/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma3058/src/$f";fi
done <ma2967/upstream-root.git-blobs


ln -sfn "$r/ma3044/upstream/zeros3_df94_test.go" ma3058/src/
cp ma3058/compact_test.go ma3058/src/
python3 ma3058/apply.py ma3044/upstream/zeros3.go ma3058/src/zeros3.go
gofmt -w ma3058/src/zeros3.go ma3058/src/compact_test.go
cd ma3058/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA3058.*)$' -timeout=680s -count=1
grep -q 'MA3058 exact frame geometries=12' ../raw/compact.log
printf '0\n' >../run.exit
