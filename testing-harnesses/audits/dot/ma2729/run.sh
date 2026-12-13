#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
choice="${1:-}"
case "$choice" in
 index) opt=2720; extra=ma2720/index-small-repack-candidates.patch
        expected=440466d47d73e58b5356c03b1c8b9377d6198694;;
 direct) opt=2723; extra=ma2723/presize-repack-consolidation-rows.patch
         expected=10316ae8838ff9b253b7b4c91fac09c37f26c1ad;;
 *) echo 'Choose index or direct after qualification';exit 2;;
esac
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2729/run.exit || exit 0
for n in 2719 "$opt" 2721 2726 2728;do test "$(cat "ma$n/run.exit")" = 0;done
test "$(cat ma2721/physical.exit)" = 0
test "$(cat ma2726/filter.exit)" = 0
if [ "$opt" = 2723 ];then
 test "$(cat ma2723/physical.exit)" = 0
 test "$(cat ma2723/paired.exit)" = 0
fi
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2508/tmp/base"; owner="$r/ma2667/stage/baseline.go"
root_test="$r/ma2667/stage/root-zeros3_test.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$root_test")" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2729/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do
 [ "$(basename "$f")" != "zeros3_test.go" ] || continue
 ln -sf "$f" ma2729/src/
done
cp "$root_test" ma2729/src/zeros3_test.go
cp ma2719/select_packs_test.go "ma$opt/"{consolidate_test.go,stock_consolidate_test.go} ma2721/{raw_sampler_test.go,stock_sampler_test.go} ma2726/{pack_batch_views_test.go,stock_plan_test.go} ma2729/src/
cp "$owner" ma2729/tmp/prestamp.go
: >ma2729/raw/patch-order.txt
for p in ma2719/bounded-repack-pack-selection.patch "$extra" ma2721/bounded-raw-archive-sample-offsets.patch ma2726/pack-batches-into-finalized-slices.patch;do
 printf '=== %s ===\n' "$p" >>ma2729/raw/patch-order.txt
 patch --batch --forward --fuzz=0 ma2729/tmp/prestamp.go <"$p" >>ma2729/raw/patch-order.txt
 git hash-object ma2729/tmp/prestamp.go >>ma2729/raw/patch-order.txt
done
test "$(git hash-object ma2729/tmp/prestamp.go)" = "$expected"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2729/tmp/prestamp.go);$GOMAXPROCS"
if [[ ! -s ma2729/raw/engine.blob ]] || [[ "$(git hash-object ma2729/src/zeros3.go)" != "$(cat ma2729/raw/engine.blob)" ]] || [[ "$(cat ma2729/raw/choice)" != "$choice" ]];then
 cp ma2729/tmp/prestamp.go ma2729/src/zeros3.go
 rm -f ma2729/raw/stamp.log.stamp.sha256
 (cd ma2729/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=230s)
 git hash-object ma2729/src/zeros3.go >ma2729/raw/engine.blob
 printf '%s\n' "$choice" >ma2729/raw/choice
fi
python3 - "$owner" ma2729/tmp/prestamp.go ma2729/src/zeros3.go <<'PY' >ma2729/raw/generated.json
import json,re,sys
from pathlib import Path
owner,a,b=[Path(x).read_text() for x in sys.argv[1:]]
def body(s):
 s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
 return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def block(s,k):
 return s.split("// BEGIN "+k+"\n",1)[1].split("\n// END "+k,1)[0]
assert body(a)==body(b) and block(a,"rgProducerSums")==block(owner,"rgProducerSums")==block(b,"rgProducerSums")
print(json.dumps({"producer_closures_unchanged":True,"only_generated_regions_changed":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2729/src/zeros3.go || [[ $? == 1 ]]) >ma2729/pack-maintenance-bookkeeping.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2729/pack-maintenance-bookkeeping.patch
cmp "$tmp/zeros3.go" ma2729/src/zeros3.go
cd ma2729/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestMA2719StableRepackSelection|TestMA2719WideRepackAppliesExactly|TestMA2721PhysicalSampleExact|TestMA2726CarryFilterExact|TestMA2726StagedPackBytesMatchStockBatches|TestP3_RepackPipelineWritesIdenticalPacks|TestRepack_SourcePackLimitAcrossReopen|TestDF45ProducerIdentity'
if [ "$opt" = 2723 ];then core="$core|TestMA2723PhysicalTierMergeExact";else core="$core|TestMA2720TierConsolidationExact";fi
tests="^($core|TestMA2721SamplePositionsExact|TestMA2726PackBatchBoundariesExact|TestPack_PlanBatchesBoundaries|TestLocality_RebalanceSplitKeepsSourceOrderPerTier|TestDF72RepackRawMinBenefit|TestDF85SmallSegmentRent)$"
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=260s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=240s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
