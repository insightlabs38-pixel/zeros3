#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2814/run.exit || exit 0
test -s ma2811/raw/summary.json
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2814/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2814/src/;done
cp ma2811/seal_test.go ma2777/archive_locator_test.go ma2814/src/
python3 ma2814/generate.py "$owner" ma2814/tmp/unstamped.go
gofmt -w ma2814/tmp/unstamped.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2814/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2814/raw/engine.blob ]] || [[ "$(git hash-object ma2814/src/zeros3.go)" != "$(cat ma2814/raw/engine.blob)" ]];then
 cp ma2814/tmp/unstamped.go ma2814/src/zeros3.go
 rm -f ma2814/raw/stamp.log.stamp.sha256
 (cd ma2814/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2814/src/zeros3.go >ma2814/raw/engine.blob
fi
python3 - "$owner" ma2814/tmp/unstamped.go ma2814/src/zeros3.go <<'PY' >ma2814/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2814/src/zeros3.go || [[ $? == 1 ]]) >ma2814/sealed-segment-footer-reservation.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2814/sealed-segment-footer-reservation.patch >ma2814/raw/reapply.log
cmp "$tmp/zeros3.go" ma2814/src/zeros3.go
cd ma2814/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go seal_test.go archive_locator_test.go "$r"/ma2811/raw/summary.json "$r"/ma2777/raw/archive-input.sha256)"
export MA2811_TAIL=sealed MA2811_PAIR=sealed MA2811_RECORDS=65536
core='TestMA2811Seal|TestDF45ProducerIdentity|TestDF61MixedSegmentsAndUpgrade|TestP1C_(RolloverSealsIntoVerifiablePacks|ReadersNeverSeeMissingOffsetsAcrossSeal|SharedReaderSurvivesSealByOwner)|TestDF37RotateActiveSegmentPlacesHistory'
run_phase v1 ../raw/v1.log env MA2811_VERSION=1 go test -short -v -run '^TestMA2811Seal$' -count=1 -timeout=180s
run_phase focus ../raw/focus.log env MA2811_VERSION=2 go test -short -v -run "^($core)$" -count=1 -timeout=280s
run_phase race ../raw/race.log env MA2811_VERSION=2 go test -race -short -v -run "^($core)$" -count=1 -timeout=310s
run_phase cuts ../raw/cuts.log go test -v -run '^TestDF37RotateCrash$' -count=1 -timeout=210s
python3 - "$r/ma2811/raw/summary.json" ../raw/{v1,focus,race}.log <<'PY' >../raw/byte-proof.txt
import json,re,sys
from pathlib import Path
ref=json.loads(Path(sys.argv[1]).read_text())
for v,p in zip((1,2,2),sys.argv[2:]):
 s=Path(p).read_text()
 m=re.search(r"MA2811 version=(\d+) rows=(\d+) arm=sealed pair=sealed file=([\da-f]+) bytes=(\d+) signed=8",s)
 assert m is not None
 expect=ref[f"{v}/65536"]["exact"]
 assert m.group(1)==str(v) and m.group(2)=="65536" and m.group(3)==expect["file"] and m.group(4)==expect["bytes"]
 print(f"format {v}, 65536 rows, eight signed responses, exact file {m.group(3)}")
PY
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
