#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma3042/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3042/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3042/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma3042/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma3042/src/$f";fi
done <ma2967/upstream-root.git-blobs


cp ma3042/identity_test.go ma3042/src/
python3 ma3042/apply.py ma2967/upstream/zeros3.go ma3042/src/zeros3.go
gofmt -w ma3042/src/zeros3.go ma3042/src/identity_test.go
cd ma3042/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go identity_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA3042.*)$' -timeout=520s -count=1
grep -q 'MA3042 exact signed session opens=288' ../raw/focus.log
grep -q 'MA3042 exact signed groups=5' ../raw/focus.log
grep -q 'MA3042 exact open inode and bounds=5' ../raw/focus.log
printf '0\n' >../run.exit
