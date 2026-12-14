#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2902/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2902/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
base=ma2667/stage/baseline.go
test "$(git hash-object "$base")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2902/src/;done
bash ma2884/upstream-overlay.sh
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2902/src/$f";fi
done <ma2884/upstream-root.git-blobs
cp ma2902/ext4_linux_test.go ma2777/archive_locator_test.go ma2902/src/
cp ma2884/upstream/zeros3.go ma2902/tmp/df91.go
patch --batch --fuzz=0 ma2902/tmp/df91.go <ma2884/sealed-df91-local-locator-suite.patch
test "$(git hash-object ma2902/tmp/df91.go)" = "$(cat ma2884/raw/engine.blob)"
python3 ma2883/apply.py ma2902/tmp/df91.go ma2902/src/zeros3.go
gofmt -w ma2902/src/zeros3.go
cd ma2902/src
input="$(sha256sum zeros3.go ext4_linux_test.go archive_locator_test.go)"
export AUDIT_INPUT_KEY="$(go version);$input;$GOMAXPROCS"
run_phase ext4 ../raw/ext4.log go test -short -v -run '^TestMA2902AppliedReopen$' -timeout=430s -count=1
printf '0\n' >../run.exit
