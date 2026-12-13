#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2700/run.exit || exit 0
for n in 2682 2683 2685 2687 2690 2692;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2700/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
base="$r/ma2682/src";sealed="$base/zeros3.go";test "$(git hash-object "$sealed")" = f49307ea8eff969b10a2042093dfc12e7f6a265d
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export MA2679_SOURCE="$r/ma2667/stage/baseline.go" MA2683_SOURCE="$r/ma2667/stage/baseline.go"
export MA2690_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz" MA2683_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz" MA2687_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz"
export MA2679_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2680_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export MA2668_SOURCE="$MA2679_SOURCE" MA2668_CMAKE="$MA2679_CMAKE" MA2681_DENSE="$r/ma2676/tmp/build-amd64" ZEROS3_TEST_PRE_FB16="$r/ma2681/tmp/pre-fb16"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2700/src/;done
cp ma2683/{manifest_pass_test.go,stock_manifest_test.go} ma2685/wide_manifest_test.go ma2687/{stock_store_manifest_test.go,store_manifest_test.go} ma2690/{delta_classification_test.go,stock_delta_export_test.go} ma2700/src/
cp "$sealed" ma2700/tmp/prestamp.go
: >ma2700/raw/patch-order.txt
for p in ma2683/read-verified-manifests-once.patch ma2687/stored-manifest-single-decode.patch ma2690/delta-inventory-count-and-bitmap.patch ma2692/bundle-read-binary-digests-directly.patch;do
 printf '=== %s ===\n' "$p" >>ma2700/raw/patch-order.txt
 patch --batch --forward --fuzz=0 ma2700/tmp/prestamp.go <"$p" >>ma2700/raw/patch-order.txt
 git hash-object ma2700/tmp/prestamp.go >>ma2700/raw/patch-order.txt
done
test "$(git hash-object ma2700/tmp/prestamp.go)" = 0a288b7f1fac689a461f91c04e6dd41cb931fb8f
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$sealed" ma2700/tmp/prestamp.go);$GOMAXPROCS"
if [[ ! -s ma2700/raw/engine.blob ]] || [[ "$(git hash-object ma2700/src/zeros3.go)" != "$(cat ma2700/raw/engine.blob)" ]];then
 cp ma2700/tmp/prestamp.go ma2700/src/zeros3.go
 rm -f ma2700/raw/stamp.log.stamp.sha256
 (cd ma2700/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=230s)
 git hash-object ma2700/src/zeros3.go >ma2700/raw/engine.blob
fi
python3 - "$sealed" ma2700/tmp/prestamp.go ma2700/src/zeros3.go <<'PY' >ma2700/raw/generated.json
import re,sys,json
from pathlib import Path
orig,a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,k):
    return s.split("// BEGIN "+k+"\n",1)[1].split("\n// END "+k,1)[0]
assert block(orig,"rgProducerSums")==block(a,"rgProducerSums")==block(b,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$sealed" ma2700/src/zeros3.go || [[ $? == 1 ]]) >ma2700/replay-addon-manifests-and-delta.patch
cp "$sealed" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2700/replay-addon-manifests-and-delta.patch;cmp "$tmp/zeros3.go" ma2700/src/zeros3.go
cd ma2700/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3*_test.go {manifest_pass,stock_manifest,wide_manifest,stock_store_manifest,store_manifest,delta_classification,stock_delta_export}_test.go "$MA2683_CURL" "$MA2679_CMAKE" "$MA2681_DENSE" "$ZEROS3_TEST_PRE_FB16")"
tests='^Test(DF89|DF90|FB16|Bundle|DeltaBundle|Snapshot|DF45ProducerIdentity$|MA2676ChurnedCatalog|MA2679BundleProof|MA2680SizedBranch|MA2681SparseAndActual|MA2683OneManifest|MA2685WideManifest|MA2687StoredManifest|MA2690DeltaExport)'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=290s
tests='^(TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ImportProofsRepairAndFailClosed|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer|TestMA2683OneManifestPassPreservesDescriptors|TestMA2685WideManifestProjectionKeepsExactOrder|TestMA2687StoredManifestVerificationExact|TestMA2690DeltaExportExact)$'
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=285s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
