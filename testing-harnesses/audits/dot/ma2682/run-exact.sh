#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
if [[ -f ma2682/run.exit && $(<ma2682/run.exit) == 0 ]];then exit 0;fi
for n in 2676 2679 2680 2681;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
sealed="$r/ma2676/src/zeros3.go"; owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$sealed")" = 54f01f573f2c01c3208f668510d04d474c40e26a
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object ma2680/src/zeros3.go)" = "$(cat ma2680/raw/engine.blob)"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2682/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
export MA2679_SOURCE="$owner" MA2679_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2680_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export MA2668_SOURCE="$MA2679_SOURCE" MA2668_CMAKE="$MA2679_CMAKE"
export MA2681_DENSE="$r/ma2676/tmp/build-amd64" ZEROS3_TEST_PRE_FB16="$r/ma2681/tmp/pre-fb16"
test -x "$MA2681_DENSE";test -x "$ZEROS3_TEST_PRE_FB16"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
base="$r/ma2676/src"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2682/src/;done
cp ma2679/{proof_buffers_test.go,stock_proof_test.go} ma2680/{branch_reply_test.go,old_reply_test.go} ma2681/dense_process_test.go ma2682/src/
cp "$sealed" ma2682/tmp/prestamp.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2680/src/zeros3.go || [[ $? == 1 ]]) >ma2682/tmp/projection.patch
for patchfile in ma2679/bounded-import-proof-copy-reuse.patch ma2682/tmp/projection.patch;do patch --batch --fuzz=0 ma2682/tmp/prestamp.go <"$patchfile";done
git hash-object ma2682/tmp/prestamp.go >ma2682/raw/prestamp.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$sealed" ma2682/tmp/prestamp.go "$MA2681_DENSE" "$ZEROS3_TEST_PRE_FB16");$GOMAXPROCS"
if [ ! -s ma2682/raw/engine.blob ] || [ "$(git hash-object ma2682/src/zeros3.go)" != "$(cat ma2682/raw/engine.blob)" ];then
 cp ma2682/tmp/prestamp.go ma2682/src/zeros3.go
 rm -f ma2682/raw/stamp.log.stamp.sha256
 (cd ma2682/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
 git hash-object ma2682/src/zeros3.go >ma2682/raw/engine.blob
fi
python3 - "$owner" ma2682/tmp/prestamp.go ma2682/src/zeros3.go <<'PY' >ma2682/raw/generated.json
import re,sys,json
from pathlib import Path
owner,a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,key):
    return s.split("// BEGIN "+key+"\n",1)[1].split("\n// END "+key,1)[0]
assert block(a,"rgProducerSums")==block(b,"rgProducerSums")==block(owner,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$sealed" ma2682/src/zeros3.go || [[ $? == 1 ]]) >ma2682/df89-df90-replay-and-sparse-projection-addon.patch
cp "$sealed" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2682/df89-df90-replay-and-sparse-projection-addon.patch;cmp "$tmp/zeros3.go" ma2682/src/zeros3.go
cd ma2682/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3_df89*_test.go zeros3_df90_test.go {proof_buffers,stock_proof,branch_reply,old_reply,dense_process,catalog_holdout,zeros3_fb16_projection}_test.go "$MA2679_CMAKE")"
tests='^(TestDF45ProducerIdentity|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF89RestorePipelineMatchesSequential|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestMA2668ExactBundleRecordsAcrossReaderVariants|TestMA2679BundleProofCopiesStayExactOnHealthyReuse|TestDF90ImportProofsRepairAndFailClosed|TestDF90ExportCanonicalAcrossStoreHistories|TestMA2680SizedBranchReplyMatchesAppend|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer|TestFB16SignedProjectionReplication)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=240s
tests='^(TestDF89DF90SnapshotBundleRestoreLifecycle|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestMA2679BundleProofCopiesStayExactOnHealthyReuse|TestDF90ImportProofsRepairAndFailClosed|TestMA2680SizedBranchReplyMatchesAppend|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer)$'
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=210s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
