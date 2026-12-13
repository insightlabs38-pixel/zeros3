#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2827/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2827/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256 ZEROS3_CHUNK_CACHE_MIB=0
owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2827/src/;done
python3 ma2822/generate.py "$owner" ma2827/tmp/peek.go
python3 ma2825/guard.py ma2827/tmp/peek.go ma2827/tmp/guarded.go
python3 ma2827/clean.py ma2827/tmp/guarded.go ma2827/tmp/unstamped.go
cp ma2777/archive_locator_test.go ma2827/src/
sed -e 's/TestMA2808Publish/TestMA2827FullPublish/' -e 's@publishPackExact(tierHot, path, entries, \&b.sum)@publishPack(tierHot, path, entries)@' ma2808/publish_test.go >ma2827/src/full_publish_test.go
gofmt -w ma2827/tmp/unstamped.go ma2827/src/full_publish_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2827/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2827/raw/engine.blob ]] || [[ "$(git hash-object ma2827/src/zeros3.go)" != "$(cat ma2827/raw/engine.blob)" ]];then
 cp ma2827/tmp/unstamped.go ma2827/src/zeros3.go
 rm -f ma2827/raw/stamp.log.stamp.sha256
 (cd ma2827/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2827/src/zeros3.go >ma2827/raw/engine.blob
fi
python3 - "$owner" ma2827/tmp/unstamped.go ma2827/src/zeros3.go <<'PY' >ma2827/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2827/src/zeros3.go || [[ $? == 1 ]]) >ma2827/sealed-small-raw-verifier-buffer.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2827/sealed-small-raw-verifier-buffer.patch >ma2827/raw/reapply.log
cmp "$tmp/zeros3.go" ma2827/src/zeros3.go
cd ma2827/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go full_publish_test.go archive_locator_test.go)"
export MA2808_SHAPE=short MA2808_ROWS=1024 MA2808_MODE=sealed MA2808_PAIR=sealed
run_phase signed-v1 ../raw/signed-v1.log env ZEROS3_PACK_FORMAT=1 MA2808_VERSION=1 go test -short -v -run '^TestMA2827FullPublish$' -count=1 -timeout=180s
core='TestMA2827FullPublish|TestDF45ProducerIdentity|TestPack_StatsAndVerifyReportPhysicalLayout|TestDF22RemoteOffloadReadRecallCollect|TestDF55DeepVerifyFewGetsAndExact|TestDF55DeepVerifyPayloadColdControl|TestDF55DeepVerifySeedsDiskCache'
run_phase focus ../raw/focus.log env ZEROS3_PACK_FORMAT=2 MA2808_VERSION=2 go test -short -v -run "^($core)$" -count=1 -timeout=280s
run_phase race ../raw/race.log env ZEROS3_PACK_FORMAT=2 MA2808_VERSION=2 go test -race -short -v -run "^($core)$" -count=1 -timeout=310s
python3 - "$r/ma2808/raw/summary.json.gz" ../raw/{signed-v1,focus,race}.log <<'PY2' >../raw/byte-proof.txt
import gzip,json,re,sys
from pathlib import Path
with gzip.open(sys.argv[1],"rt") as f: ref=json.load(f)
for v,p in zip(("1","2","2"),sys.argv[2:]):
 line=next(l for l in Path(p).read_text().splitlines() if "MA2808 shape=short" in l)
 row=dict(re.findall(r"(\w+)=([\w-]+)",line))
 for key in ("rows","encoded","body","file","bytes","signed"):
  assert row[key]==ref[v+"/short"]["exact"][key],(key,row,ref[v+"/short"])
 print(f"format {v}, exact full-verifier publication {row['file']}, signed={row['signed']}")
PY2
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
