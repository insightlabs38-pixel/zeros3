#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
if [[ "${MA2885_SEED_ONLY:-0}" == 1 ]];then
 test ! -d ma2885/tmp/native-authority-groups || exit 0
else
 test ! -f ma2885/run.exit || exit 0
fi
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2885/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2884/upstream-overlay.sh
test "$(git hash-object ma2884/upstream/zeros3.go)" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2885/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2885/src/$f";fi
done <ma2884/upstream-root.git-blobs
cp ma2885/seal_test.go ma2885/src/
python3 ma2885/apply.py ma2884/upstream/zeros3.go ma2885/src/zeros3.go
gofmt -w ma2885/src/zeros3.go
cd ma2885/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go seal_test.go);$GOMAXPROCS"
if [[ "${MA2885_SEED_ONLY:-0}" == 1 ]];then
 run_phase seed ../raw/seed.log go test -short -v -run '^TestMA2885AuthoritySeals$' -timeout=500s -count=1
 exit 0
fi
run_phase seals ../raw/seals.log go test -short -v -run '^TestMA2885AuthoritySeals$' -timeout=500s -count=1
printf '0
' >../run.exit
