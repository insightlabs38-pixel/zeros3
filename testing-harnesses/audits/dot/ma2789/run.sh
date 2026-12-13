#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2789/run.exit || exit 0
test "$(cat ma2785/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2789/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go";gen="$r/ma2785/lazy/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2789/src/;done
cp ma2785/tmp/{native_probe_test,cold_corpus_test}.go ma2789/src/
python3 ma2789/generate.py "$owner" "$gen" ma2789/tmp/unstamped.go
gofmt -w ma2789/tmp/unstamped.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2789/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2789/raw/engine.blob ]] || [[ "$(git hash-object ma2789/src/zeros3.go)" != "$(cat ma2789/raw/engine.blob)" ]];then
 cp ma2789/tmp/unstamped.go ma2789/src/zeros3.go
 rm -f ma2789/raw/stamp.log.stamp.sha256
 (cd ma2789/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2789/src/zeros3.go >ma2789/raw/engine.blob
fi
python3 - "$owner" ma2789/tmp/unstamped.go ma2789/src/zeros3.go <<'PY' >ma2789/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2789/src/zeros3.go || [[ $? == 1 ]]) >ma2789/sealed-lazy-hot-read.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2789/sealed-lazy-hot-read.patch >ma2789/raw/reapply.log
cmp "$tmp/zeros3.go" ma2789/src/zeros3.go
cd ma2789/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go);$(sha256sum "$r"/ma2785/raw/input-cold.sha256 "$r"/ma2768/raw/input-large.sha256)"
core='TestTier_(LocatorPreferenceDifferential|LifecycleCompactMoveReads)|TestPack_(DuplicateCopiesCorruptionPreference|MixedManifestSpansLooseAndPacked)|TestRepack_DuplicatePackedLocations|TestRepPackedCopyFallback|TestDF45ProducerIdentity|TestMA2785ReadPackBytes'
export MA2783_MODE=sealed MA2783_PAIR=sealed
export MA2783_FIXTURE="$r/ma2785/tmp/cold-fixture" MA2783_RECORDS=131072 MA2783_SHAPE=cold MA2777_SAMPLE_ARCHIVES="$MA2777_ARCHIVES"
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=245s
grep -q 'shape=cold arm=sealed pair=sealed hit=100 requests=24576' ../raw/focus.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=280s
grep -q 'shape=cold arm=sealed pair=sealed hit=100 requests=24576' ../raw/race.log
run_phase large ../raw/large.log env MA2783_FIXTURE="$r/ma2768/tmp/fixture-large" MA2783_RECORDS=524288 MA2783_SHAPE=large MA2777_SAMPLE_ARCHIVES= go test -short -v -run '^TestMA2785ReadPackBytes$' -count=1 -timeout=145s
grep -q 'shape=large arm=sealed pair=sealed hit=100 requests=24576' ../raw/large.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
