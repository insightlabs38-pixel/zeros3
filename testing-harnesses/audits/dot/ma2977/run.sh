#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2977/run.exit || exit 0
. ./run-tools/run_phase.sh
grep -q "^--- PASS: TestMA2976CandidateOracle" ma2976/raw/oracle.log
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2977/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
test "$(git hash-object ma2967/upstream/zeros3.go)" = bcdd973656f44d850732d9949b40186f7c7b0b07
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2977/src/;done
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "ma2977/src/$f";fi
done <ma2884/upstream-root.git-blobs
while read -r h f;do
 if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2967/upstream/$f" "ma2977/src/$f";fi
done <ma2967/upstream-root.git-blobs
cp ma2977/compact_test.go ma2977/src/
python3 ma2976/apply.py ma2967/upstream/zeros3.go ma2977/tmp/first.go
gofmt -w ma2977/tmp/first.go
python3 ma2977/apply.py ma2977/tmp/first.go ma2977/src/zeros3.go
python3 ma2976/oracle.py ma2967/upstream/zeros3_df92_test.go ma2977/src/adapted_oracle_test.go
gofmt -w ma2977/src/zeros3.go ma2977/src/adapted_oracle_test.go
cd ma2977/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go adapted_oracle_test.go);$GOMAXPROCS"
run_phase compact ../raw/compact.log go test -short -v -run '^(TestMA2977NativeInventory|TestMA2977CandidateOracle)$' -timeout=820s -count=1
printf '0
' >../run.exit
