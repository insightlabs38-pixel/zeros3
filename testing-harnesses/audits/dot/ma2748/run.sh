#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2745/run.exit ]] || grep -q 'phase .* exited' ma2745/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2748/run.exit || exit 0
test "$(cat ma2744/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2748/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2748/src/;done
cp ma2744/record_group_append_test.go ma2748/src/
python3 ma2748/generate.py "$owner" ma2748/tmp/unstamped.go
gofmt -w ma2748/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2748/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2748/raw/engine.blob ]] || [[ "$(git hash-object ma2748/src/zeros3.go)" != "$(cat ma2748/raw/engine.blob)" ]];then
 cp ma2748/tmp/unstamped.go ma2748/src/zeros3.go
 rm -f ma2748/raw/stamp.log.stamp.sha256
 (cd ma2748/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2748/src/zeros3.go >ma2748/raw/engine.blob
fi
python3 - "$owner" ma2748/tmp/unstamped.go ma2748/src/zeros3.go <<'PY' >ma2748/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2748/src/zeros3.go || [[ $? == 1 ]]) >ma2748/sealed-authority-group-append-buffers.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2748/sealed-authority-group-append-buffers.patch >ma2748/raw/reapply.log
cmp "$tmp/zeros3.go" ma2748/src/zeros3.go
cd ma2748/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed)|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
for shape in 0 1;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2744_SHAPE="$shape" MA2744_ARM=clean MA2744_PAIR=clean go test -short -v -run '^TestMA2744NativeGroupedAppend$' -count=1 -timeout=130s
done
grep -q 'sha256=18ad5171374c229e695eef0595a8d034811d08ff30e685f056f69ce191ebd71e' ../raw/shape-0.log
grep -q 'sha256=cc724b49aed944107db0acdcc0bd63c66772386aedcee1f8e931e1c0add59bee' ../raw/shape-1.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=250s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
