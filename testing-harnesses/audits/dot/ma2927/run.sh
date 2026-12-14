#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2927/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2927/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2884/upstream-overlay.sh
owner="$r/ma2884/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2927/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma2927/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma2927/src/zeros3.go
grep -q "MA2925 complete exact signed=144" ma2925/raw/native-proof.txt
python3 ma2925/apply.py "$owner" ma2927/tmp/experiment.go
python3 ma2927/clean.py ma2927/tmp/experiment.go ma2927/tmp/unstamped.go
cp ma2927/compact_test.go ma2927/src/
gofmt -w ma2927/tmp/unstamped.go ma2927/src/compact_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2927/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2927/raw/engine.blob ]] || [[ "$(git hash-object ma2927/src/zeros3.go)" != "$(cat ma2927/raw/engine.blob)" ]];then
 cp ma2927/tmp/unstamped.go ma2927/src/zeros3.go
 rm -f ma2927/raw/stamp.log.stamp.sha256
 (cd ma2927/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2927/src/zeros3.go >ma2927/raw/engine.blob
fi
python3 - "$owner" ma2927/tmp/unstamped.go ma2927/src/zeros3.go <<'PY' >ma2927/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2927/src/zeros3.go || [[ $? == 1 ]]) >ma2927/sealed-df91-authority-handle-close.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2927/sealed-df91-authority-handle-close.patch >ma2927/raw/reapply.log
cmp "$tmp/zeros3.go" ma2927/src/zeros3.go
cd ma2927/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go compact_test.go)"
core='TestMA2927GroupedClose|TestB9FrameScan|TestDF91GroupedDefault|TestDF45ProducerIdentity|TestB9MixedLegacyAndGrouped|TestB9GroupFaults|TestB9GroupedLifecycle|TestB9ConcurrentGrouped|TestB9CrossProcess|TestB9OnlineMaintenance|TestB9ActiveGroupReclaimed'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=390s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=680s
for log in ../raw/{focus,race}.log;do
 grep 'MA2927 exact signed=88 groups=256 no-retained-handles current-peer=unaffected' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
