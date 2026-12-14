#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3046/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3046/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
old="$r/ma2967/upstream/zeros3.go"
bash ma3044/upstream-overlay.sh
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3046/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma3046/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma3046/src/zeros3.go
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2967/upstream/$f" "ma3046/src/$f";fi
done <ma2967/upstream-root.git-blobs
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma3044/upstream/$f" "ma3046/src/$f";fi
done <ma3044/upstream-root.git-blobs
for stage in ma3033 ma3039 ma3040;do test -s "$stage/raw/build-artifacts.txt";done
grep -q 'MA3040 exact payload error controls=7' ma3040/raw/race.log
for pair in "ma3033 sealed-df9293-bundle-reader-and-planner.patch reader" "ma3039 sealed-df9293-comprehensive-audit-portfolio-with-bundle-reader.patch portfolio" "ma3040 sealed-df9293-bundle-planner-with-typed-delta-base.patch base";do
 read -r stage patchfile part <<<"$pair"
 target="ma3046/tmp/$part.go"
 cp "$old" "$target"
 patch --batch --fuzz=0 "$target" <"$stage/$patchfile"
 test "$(git hash-object "$target")" = "$(cat "$stage/raw/engine.blob")"
done
cp ma2971/compact_test.go ma3046/src/
cp ma2948/compact_test.go ma3046/src/abrupt_test.go
cp ma2998/clean_test.go ma3046/src/direct_test.go
cp ma3028/clean_test.go ma3046/src/catalog_test.go
cp ma3010/clean_test.go ma3046/src/export_test.go
cp ma3015/clean_test.go ma3046/src/sparse_test.go
cp ma3020/clean_test.go ma3046/src/cancel_test.go
cp ma3029/clean_test.go ma3046/src/single_digest_test.go
cp ma3033/clean_test.go ma3046/src/reader_test.go
python3 ma3043/compose.py ma3046/tmp/reader.go ma3046/tmp/portfolio.go ma3046/tmp/base.go ma3046/tmp/old-composed.go
python3 ma3046/strip-generated.py "$old" ma3046/tmp/old-composed.go ma3046/tmp/audit-only.patch
cp "$owner" ma3046/tmp/unstamped.go
patch --batch --fuzz=0 ma3046/tmp/unstamped.go <ma3046/tmp/audit-only.patch >ma3046/raw/port.log
cp ma3046/tmp/unstamped.go "$tmp/inverse.go"
patch --batch --fuzz=0 -R "$tmp/inverse.go" <ma3046/tmp/audit-only.patch >>ma3046/raw/port.log
cmp "$tmp/inverse.go" "$owner"
printf 'DF94 semantic inverse exact: %s\n' "$(git hash-object "$tmp/inverse.go")" >>ma3046/raw/port.log
python3 ma3014/apply.py "$old" ma3046/tmp/diff-proto.go
gofmt -w ma3046/tmp/diff-proto.go
python3 ma3017/clean.py ma3046/tmp/diff-proto.go ma3046/tmp/reference-unused.go ma3046/src/diff_reference_test.go fused
gofmt -w ma3046/src/diff_reference_test.go
gofmt -w ma3046/tmp/unstamped.go ma3046/src/compact_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3046/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3046/raw/engine.blob ]] || [[ "$(git hash-object ma3046/src/zeros3.go)" != "$(cat ma3046/raw/engine.blob)" ]];then
 cp ma3046/tmp/unstamped.go ma3046/src/zeros3.go
 rm -f ma3046/raw/stamp.log.stamp.sha256
 (cd ma3046/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3046/src/zeros3.go >ma3046/raw/engine.blob
fi
python3 - "$owner" ma3046/tmp/unstamped.go ma3046/src/zeros3.go <<'PY' >ma3046/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3046/src/zeros3.go || [[ $? == 1 ]]) >ma3046/sealed-df94-independent-audit-portfolio.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3046/sealed-df94-independent-audit-portfolio.patch >ma3046/raw/reapply.log
cmp "$tmp/zeros3.go" ma3046/src/zeros3.go
cd ma3046/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go compact_test.go abrupt_test.go direct_test.go catalog_test.go export_test.go sparse_test.go cancel_test.go single_digest_test.go diff_reference_test.go reader_test.go zeros3_df93_test.go zeros3_df94_test.go)"
core='TestMA3033PayloadErrors|TestDF90ReaderPipelineOrderAndErrorPrecedence|TestMA3015Threshold|TestMA3020FailedA|TestObjectDiff_CrossCheckAgainstIndependentComputation|TestM8G_CredentialSeparation_Diff|TestDF93DiffFetchesConcurrently|TestMA3010MapHandoff|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ExportWriterFailureStopsWorkers|TestDF90DeltaCorruptPackedBaseReference|TestDF90DeltaCorruptInlineBaseManifest|TestBundleDelta_ExportImportRestoresTargetOverBase|TestMA3028.*|TestMA3029.*|TestDF89SnapshotMemoFollowsStoredBytes|TestDF89SnapshotMemoRereadsPages|TestDF89GraphMarkUsesMemo|TestMA2998.*|TestMA2971StatsContinuesAfterEntryDisappears|TestDF92DF93Combined|TestDF93.*|TestConcurrency_StatsDuringWrites|TestConcurrency_VerifyDuringWrites|TestDF45ProducerIdentity|TestMA2948AbruptRegroup|TestDF94.*'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=850s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=1050s
for log in ../raw/{focus,race}.log;do
 grep 'MA2971 clean disappearance exact=2' "$log"
 grep '^--- PASS: TestDF92DF93Combined' "$log"
 grep 'MA2948 complete signed=96' "$log"
 grep '^--- PASS: TestDF93ReachabilityMatchesOracle' "$log"
 grep '^--- PASS: TestDF93ReachabilityConcurrent' "$log"
 grep 'MA2998 official archive signed=36' "$log"
 grep 'MA2998 repeated identities exact' "$log"
 grep 'MA3028 hash limit parity exact=30' "$log"
 grep 'MA3028 selector exact=8' "$log"
 grep 'MA3029 signed single-digest comparisons exact=18' "$log"
 grep '^--- PASS: TestDF89SnapshotMemoRereadsPages' "$log"
 grep '^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle' "$log"
 grep 'MA3010 map handoff exact=65538' "$log"
 grep '^--- PASS: TestDF94MatchLocalEquivalence' "$log"
 grep '^--- PASS: TestDF94PlanSrcLimitOutcomeExact' "$log"
 grep '^--- PASS: TestDF94WIndexBuildBatched' "$log"
 grep '^--- PASS: TestDF90DeltaCorruptPackedBaseReference' "$log"
 grep '^--- PASS: TestDF90DeltaCorruptInlineBaseManifest' "$log"
 grep 'MA3033 exact payload error controls=7' "$log"
 grep '^--- PASS: TestDF90ReaderPipelineOrderAndErrorPrecedence' "$log"
 grep 'MA3015 threshold controls exact=6' "$log"
 grep 'MA3020 exact A errors=12 canceled=12' "$log"
 grep '^--- PASS: TestObjectDiff_CrossCheckAgainstIndependentComputation' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
