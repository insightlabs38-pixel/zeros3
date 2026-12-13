#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2853/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2853/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2853/src/;done
python3 ma2849/generate.py "$owner" ma2853/tmp/eager.go
python3 ma2851/clip.py ma2853/tmp/eager.go ma2853/tmp/clipped.go
python3 ma2853/clean.py ma2853/tmp/clipped.go ma2853/tmp/unstamped.go
cp ma2853/gate_test.go ma2848/descriptor_test.go ma2849/lifetime_test.go ma2850/publish_test.go ma2777/archive_locator_test.go ma2853/src/
sed -e 's/ma2849Needles/packNeedles/g;s/ma2849Needle/packNameNeedle/g' ma2851/alias_test.go >ma2853/src/alias_test.go
gofmt -w ma2853/tmp/unstamped.go ma2853/src/alias_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2853/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2853/raw/engine.blob ]] || [[ "$(git hash-object ma2853/src/zeros3.go)" != "$(cat ma2853/raw/engine.blob)" ]];then
 cp ma2853/tmp/unstamped.go ma2853/src/zeros3.go
 rm -f ma2853/raw/stamp.log.stamp.sha256
 (cd ma2853/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2853/src/zeros3.go >ma2853/raw/engine.blob
fi
python3 - "$owner" ma2853/tmp/unstamped.go ma2853/src/zeros3.go <<'PY' >ma2853/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2853/src/zeros3.go || [[ $? == 1 ]]) >ma2853/sealed-closed-pack-signature-column.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2853/sealed-closed-pack-signature-column.patch >ma2853/raw/reapply.log
cmp "$tmp/zeros3.go" ma2853/src/zeros3.go
cd ma2853/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go gate_test.go descriptor_test.go lifetime_test.go publish_test.go archive_locator_test.go alias_test.go)"
core='TestMA2853NoOpenInstall|TestMA2851RetiredBranchDoesNotShareTail|TestMA2849SiblingsAndReplace|TestMA2850PhysicalPublish|TestB4OldReadersSurviveRetirement|TestB4DeadDigestReusedDuringPass|TestP1C_ReadersNeverSeeMissingOffsetsAcrossSeal|TestDF45ProducerIdentity'
export MA2850_MODE=sealed MA2850_PAIR=sealed
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=280s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=310s
python3 - "$r/ma2850/raw/summary.json" ../raw/{focus,race}.log <<'PY2' >../raw/byte-proof.txt
import json,re,sys
from pathlib import Path
e=json.loads(Path(sys.argv[1]).read_text())["exact"]
for p in sys.argv[2:]:
 line=next(l for l in Path(p).read_text().splitlines() if "MA2850 rows=" in l)
 v=dict(re.findall(r"(\w+)=([\w-]+)",line))
 for f in ("rows","publishes","added","exact","signed"):assert v[f]==e[f],(p,f,v,e)
 print(f"{p}: exact 4096-pack publication inventory {v['exact']}, signed={v['signed']}")
PY2
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
