#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3015/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3015/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export ZEROS3_CHUNK_CACHE_MIB=0
bash ma2967/upstream-overlay.sh
owner="$r/ma2967/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = bcdd973656f44d850732d9949b40186f7c7b0b07
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3015/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma3015/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma3015/src/zeros3.go
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2967/upstream/$f" "ma3015/src/$f";fi
done <ma2967/upstream-root.git-blobs
grep -q 'MA3012 exact exports=54' ma3012/raw/compact.log
grep -q 'MA3012 threshold controls exact=6' ma3012/raw/compact.log
python3 ma3011/apply.py "$owner" ma3015/tmp/base.go
gofmt -w ma3015/tmp/base.go
python3 ma3012/apply.py ma3015/tmp/base.go ma3015/tmp/experimental.go
gofmt -w ma3015/tmp/experimental.go
python3 ma3015/clean.py ma3015/tmp/experimental.go ma3015/tmp/unstamped.go
gofmt -w ma3015/tmp/unstamped.go
cp ma3015/clean_test.go ma3015/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3015/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3015/raw/engine.blob ]] || [[ "$(git hash-object ma3015/src/zeros3.go)" != "$(cat ma3015/raw/engine.blob)" ]];then
 cp ma3015/tmp/unstamped.go ma3015/src/zeros3.go
 rm -f ma3015/raw/stamp.log.stamp.sha256
 (cd ma3015/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3015/src/zeros3.go >ma3015/raw/engine.blob
fi
python3 - "$owner" ma3015/tmp/unstamped.go ma3015/src/zeros3.go <<'PY' >ma3015/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3015/src/zeros3.go || [[ $? == 1 ]]) >ma3015/sealed-df9293-sparse-delta-shared-list.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3015/sealed-df9293-sparse-delta-shared-list.patch >ma3015/raw/reapply.log
cmp "$tmp/zeros3.go" ma3015/src/zeros3.go
cd ma3015/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3_df93_test.go zeros3_df92_df93_test.go clean_test.go)"
core='TestMA3015.*|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ExportWriterFailureStopsWorkers|TestDF90DeltaCorruptPackedBaseReference|TestDF90DeltaCorruptInlineBaseManifest|TestDF90ImportFormatEffects|TestDF89DF90SnapshotBundleRestoreLifecycle|TestBundleDelta_ExportImportRestoresTargetOverBase|TestDF92DF93Combined|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=850s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=1050s
for log in ../raw/{focus,race}.log;do
 grep 'MA3015 threshold controls exact=6' "$log"
 grep '^--- PASS: TestDF90ExportCanonicalAcrossStoreHistories' "$log"
 grep '^--- PASS: TestDF90ExportWriterFailureStopsWorkers' "$log"
 grep '^--- PASS: TestDF90DeltaCorruptPackedBaseReference' "$log"
 grep '^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle' "$log"
 grep '^--- PASS: TestDF92DF93Combined' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
