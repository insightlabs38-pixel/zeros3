#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2976/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2976/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2976/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2976/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma2976/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma2976/compact_test.go ma2976/src/
python3 ma2976/apply.py ma2967/upstream/zeros3.go ma2976/src/zeros3.go
python3 ma2976/oracle.py ma2967/upstream/zeros3_df92_test.go ma2976/src/adapted_oracle_test.go
gofmt -w ma2976/src/zeros3.go ma2976/src/adapted_oracle_test.go
cd ma2976/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go adapted_oracle_test.go);$GOMAXPROCS"
if [[ -s ../raw/native-observed.log ]]; then
 (cd ..;sha256sum -c raw/native-observed.sha256)
 grep -q '^--- PASS: TestMA2976NativeInventory' ../raw/native-observed.log
 grep -q 'MA2976 complete exact=270' ../raw/native-observed.log
else
 run_phase native ../raw/native.log go test -short -v -run '^TestMA2976NativeInventory$' -timeout=820s -count=1
 cp ../raw/native.log ../raw/native-observed.log
 (cd ..;sha256sum raw/native-observed.log >raw/native-observed.sha256)
fi
run_phase oracle ../raw/oracle.log go test -short -v -run '^TestMA2976CandidateOracle$' -timeout=300s -count=1
printf '0
' >../run.exit
