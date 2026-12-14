#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2995/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2995/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
owner="$r/ma2967/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = bcdd973656f44d850732d9949b40186f7c7b0b07
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2995/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma2995/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma2995/src/zeros3.go
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2967/upstream/$f" "ma2995/src/$f";fi
done <ma2967/upstream-root.git-blobs
for stage in ma2989 ma2986 ma2993;do test -s "$stage/raw/build-artifacts.txt";done
grep -q 'MA2994 complete get=1728 queries=72' ma2994/raw/compact.log
python3 - ma2994/raw/result.json <<'MA2995_GATE'
import json,sys
m=json.load(open(sys.argv[1]))
assert m["signed_gets"]==1728 and m["signed_queries"]==72
g=m["comparisons"]["interleaved"]["guarded"]
quiet=m["comparisons"]["clustered"]["guarded"]
assert g["batchcpu"]["paired"]<=.95 and g["getp95"]["paired"]<=1.05
assert quiet["getp95"]["paired"]<=1.12
MA2995_GATE
cp "$owner" ma2995/tmp/base.go
cp "$owner" ma2995/tmp/ordinals.go
cp "$owner" ma2995/tmp/guarded.go
patch --batch --fuzz=0 ma2995/tmp/base.go <ma2989/sealed-df9293-portfolio-with-query-ordinals.patch
patch --batch --fuzz=0 ma2995/tmp/ordinals.go <ma2986/sealed-df9293-query-ordinal-roster.patch
patch --batch --fuzz=0 ma2995/tmp/guarded.go <ma2993/sealed-df9293-guarded-manifest-order.patch
test "$(git hash-object ma2995/tmp/base.go)" = "$(cat ma2989/raw/engine.blob)"
test "$(git hash-object ma2995/tmp/ordinals.go)" = "$(cat ma2986/raw/engine.blob)"
test "$(git hash-object ma2995/tmp/guarded.go)" = "$(cat ma2993/raw/engine.blob)"
cp ma2971/compact_test.go ma2995/src/
cp ma2948/compact_test.go ma2995/src/abrupt_test.go
cp ma2993/compact_test.go ma2995/src/guarded_test.go
python3 ma2995/compose.py ma2995/tmp/base.go ma2995/tmp/ordinals.go ma2995/tmp/guarded.go ma2995/tmp/unstamped.go
gofmt -w ma2995/tmp/unstamped.go ma2995/src/compact_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2995/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2995/raw/engine.blob ]] || [[ "$(git hash-object ma2995/src/zeros3.go)" != "$(cat ma2995/raw/engine.blob)" ]];then
 cp ma2995/tmp/unstamped.go ma2995/src/zeros3.go
 rm -f ma2995/raw/stamp.log.stamp.sha256
 (cd ma2995/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2995/src/zeros3.go >ma2995/raw/engine.blob
fi
python3 - "$owner" ma2995/tmp/unstamped.go ma2995/src/zeros3.go <<'PY' >ma2995/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2995/src/zeros3.go || [[ $? == 1 ]]) >ma2995/sealed-df9293-portfolio-with-guarded-query.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2995/sealed-df9293-portfolio-with-guarded-query.patch >ma2995/raw/reapply.log
cmp "$tmp/zeros3.go" ma2995/src/zeros3.go
cd ma2995/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go compact_test.go abrupt_test.go guarded_test.go zeros3_df93_test.go)"
core='TestMA2993GuardedPackedQuery|TestMA2971StatsContinuesAfterEntryDisappears|TestDF92DF93Combined|TestDF93.*|TestConcurrency_StatsDuringWrites|TestConcurrency_VerifyDuringWrites|TestDF45ProducerIdentity|TestMA2948AbruptRegroup|TestDF92LooseInventoryConcurrentPublish'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=850s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=1050s
for log in ../raw/{focus,race}.log;do
 grep 'MA2971 clean disappearance exact=2' "$log"
 grep '^--- PASS: TestDF92DF93Combined' "$log"
 grep 'MA2948 complete signed=96' "$log"
 grep '^--- PASS: TestDF93ReachabilityMatchesOracle' "$log"
 grep '^--- PASS: TestDF93ReachabilityConcurrent' "$log"
 grep 'MA2993 exact signed=19' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
