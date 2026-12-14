#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
# The earlier core-only run can finish before the added dependency holdout.
for attempt in $(seq 1 140); do
 if [[ -s ma2940/raw/byte-proof.txt ]] && [[ "$(grep -c 'MA2940 delta exact signed=24' ma2940/raw/byte-proof.txt)" == 2 ]];then break;fi
 sleep 6
done
test "$(grep -c 'MA2940 delta exact signed=24' ma2940/raw/byte-proof.txt)" = 2
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2946/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2946/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2884/upstream-overlay.sh
owner="$r/ma2884/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2946/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma2946/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma2946/src/zeros3.go
for stage in ma2943 ma2938 ma2940 ma2941; do test -s "$stage/raw/build-artifacts.txt"; done
grep -q 'MA2943 exact lane=unrelated signed=36' ma2943/raw/byte-proof.txt
grep -q 'MA2938 complete signed=108' ma2938/raw/byte-proof.txt
grep -q 'MA2940 delta exact signed=24' ma2940/raw/byte-proof.txt
grep -q 'MA2941 complete signed=72' ma2941/raw/byte-proof.txt
for stage_patch in ma2943/sealed-df91-zero-current-victim-validation.patch ma2938/sealed-df91-fenced-authority-reachability.patch ma2940/sealed-df91-scoped-authority-availability.patch ma2941/sealed-df91-repack-proof-scratch.patch;do
 stage="${stage_patch%%/*}"
 cp "$owner" "ma2946/tmp/$stage.go"
 patch --batch --fuzz=0 "ma2946/tmp/$stage.go" <"$stage_patch"
 test "$(git hash-object "ma2946/tmp/$stage.go")" = "$(cat "$stage/raw/engine.blob")"
 cp "$stage/compact_test.go" "ma2946/src/${stage}_test.go"
done
python3 ma2946/compose.py ma2946/tmp/ma2943.go ma2946/tmp/ma2938.go ma2946/tmp/ma2940.go ma2946/tmp/ma2941.go ma2946/tmp/unstamped.go
gofmt -w ma2946/tmp/unstamped.go ma2946/src/ma*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2946/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2946/raw/engine.blob ]] || [[ "$(git hash-object ma2946/src/zeros3.go)" != "$(cat ma2946/raw/engine.blob)" ]];then
 cp ma2946/tmp/unstamped.go ma2946/src/zeros3.go
 rm -f ma2946/raw/stamp.log.stamp.sha256
 (cd ma2946/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2946/src/zeros3.go >ma2946/raw/engine.blob
fi
python3 - "$owner" ma2946/tmp/unstamped.go ma2946/src/zeros3.go <<'PY' >ma2946/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2946/src/zeros3.go || [[ $? == 1 ]]) >ma2946/sealed-df91-maintenance-proof-portfolio.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2946/sealed-df91-maintenance-proof-portfolio.patch >ma2946/raw/reapply.log
cmp "$tmp/zeros3.go" ma2946/src/zeros3.go
cd ma2946/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go ma*_test.go)"
core='TestMA2943NoRows|TestMA2938NativeReachability|TestMA2940NativeCopyRestore|TestMA2940DeltaCopyRestore|TestMA2941FullRepack|TestB9CrossProcess|TestDF82GraphConcurrentAuthority|TestB9OnlineMaintenance|TestRepack_DuplicatePackedLocations|TestDF45ProducerIdentity|TestDF91GroupedDefault'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=680s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=920s
for log in ../raw/{focus,race}.log;do
 grep 'MA2943 exact lane=history signed=24' "$log"
 grep 'MA2943 exact lane=unrelated signed=36' "$log"
 grep 'MA2938 complete signed=108' "$log"
 grep 'MA2940 complete signed=44' "$log"
 grep 'MA2940 delta exact signed=24' "$log"
 grep 'MA2941 complete signed=72' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
