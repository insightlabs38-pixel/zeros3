#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2748/run.exit ]] || grep -q 'phase .* exited' ma2748/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2749/run.exit || exit 0
test "$(cat ma2745/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2749/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2749/src/;done
cp ma2744/record_group_append_test.go ma2745/rewrite_memory_test.go ma2749/src/
python3 ma2749/generate.py "$owner" ma2749/tmp/unstamped.go
gofmt -w ma2749/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2749/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2749/raw/engine.blob ]] || [[ "$(git hash-object ma2749/src/zeros3.go)" != "$(cat ma2749/raw/engine.blob)" ]];then
 cp ma2749/tmp/unstamped.go ma2749/src/zeros3.go
 rm -f ma2749/raw/stamp.log.stamp.sha256
 (cd ma2749/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2749/src/zeros3.go >ma2749/raw/engine.blob
fi
python3 - "$owner" ma2749/tmp/unstamped.go ma2749/src/zeros3.go <<'PY' >ma2749/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2749/src/zeros3.go || [[ $? == 1 ]]) >ma2749/sealed-authority-group-compact-survivors.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2749/sealed-authority-group-compact-survivors.patch >ma2749/raw/reapply.log
cmp "$tmp/zeros3.go" ma2749/src/zeros3.go
cd ma2749/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed)|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
for shape in 10 62;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2745_SURVIVE="$shape" MA2745_MODE=clean MA2745_PAIR=clean MA2745_HEAP=0 go test -short -v -run '^TestMA2745GroupedCarryMemory$' -count=1 -timeout=130s
done
grep -q 'sha256=efa2cb2c5bdbe0442d0b066b3529949f2fbc5a630fbfeb7f8acac6ea0bc58887' ../raw/shape-10.log
grep -q 'sha256=a753b2f3ef615d422296ddd49aef81fe44afe4a8b56ba35751644e04e919b61e' ../raw/shape-62.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=250s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
