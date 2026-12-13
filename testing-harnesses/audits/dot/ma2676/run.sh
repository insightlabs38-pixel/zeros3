#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2676/run.exit || exit 0
for n in 2667 2668 2669 2672;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
sealed="$r/ma2667/src/zeros3.go"; owner="$r/ma2667/stage/baseline.go"
# Include the separate content-churn and concurrent catalog proof holdout.
test "$(git hash-object "$sealed")" = 40d7acc3f55b9286b34db09e0e532ff48fba8462
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2676/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
export MA2668_SOURCE="$owner" MA2668_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
base="$r/ma2667/src"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2676/src/;done
cp ma2676/catalog_holdout_test.go ma2676/src/
for f in ma2668/{bundle_buffers_test.go,arm_*_test.go} ma2669/delivered_window_test.go ma2672/{catalog_scratch_test.go,stock_catalog_test.go};do
 cp "$f" ma2676/src/
done
cp "$sealed" ma2676/tmp/prestamp.go
for patchfile in ma2669/limit-restore-delivery-retention.patch ma2668/bundle-reader-scratch-and-labels.patch ma2672/per-scan-catalog-scratch.patch;do
 patch --batch --fuzz=0 ma2676/tmp/prestamp.go <"$patchfile"
done
git hash-object ma2676/tmp/prestamp.go >ma2676/raw/prestamp.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$sealed" ma2676/tmp/prestamp.go);$GOMAXPROCS"
if [ ! -s ma2676/raw/engine.blob ] || [ "$(git hash-object ma2676/src/zeros3.go)" != "$(cat ma2676/raw/engine.blob)" ];then
 cp ma2676/tmp/prestamp.go ma2676/src/zeros3.go
 rm -f ma2676/raw/stamp.log.stamp.sha256
 (cd ma2676/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
 git hash-object ma2676/src/zeros3.go >ma2676/raw/engine.blob
fi
python3 - "$owner" ma2676/tmp/prestamp.go ma2676/src/zeros3.go <<'PY' >ma2676/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$sealed" ma2676/src/zeros3.go || [[ $? == 1 ]]) >ma2676/df89-df90-bounded-memory-addon.patch
cp "$sealed" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2676/df89-df90-bounded-memory-addon.patch
cmp "$tmp/zeros3.go" ma2676/src/zeros3.go
cd ma2676/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3_df89*_test.go zeros3_df90_test.go {catalog_holdout,catalog_scratch,stock_catalog,arm_stock,arm_labels,arm_raw,bundle_buffers,delivered_window}_test.go "$MA2668_CMAKE")"
tests='^(TestDF45ProducerIdentity|TestMA2668ExactBundleRecordsAcrossReaderVariants|TestMA2669RestoreDeliveryWindowFollowsLaunchBoundary|TestMA2672CatalogScratchMatchesStock|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF89GraphMarkUsesMemo|TestDF89SnapshotMemoFollowsStoredBytes|TestDF89SnapshotMemoRereadsPages|TestDF89RestorePipelineMatchesSequential|TestDF90ReaderPipelineOrderAndErrorPrecedence|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ImportFormatEffects|TestMA2660PointScanRejectsSizeDriftBeforeUpload|TestMA2662ReopenWaitsForOwnLastStoreClose)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=260s
race='^(TestMA2668ExactBundleRecordsAcrossReaderVariants|TestMA2669RestoreDeliveryWindowFollowsLaunchBoundary|TestMA2672CatalogScratchMatchesStock|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF89SnapshotMemoRereadsPages|TestDF89RestorePipelineMatchesSequential|TestDF90ReaderPipelineOrderAndErrorPrecedence|TestMA2662ReopenWaitsForOwnLastStoreClose)$'
run_phase race ../raw/race.log go test -race -short -v -run "$race" -count=1 -timeout=220s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
