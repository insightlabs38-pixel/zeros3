#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2749/run.exit ]] || grep -q 'phase .* exited' ma2749/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2754/run.exit || exit 0
test "$(cat ma2750/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2754/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2754/src/;done
cp ma2744/record_group_append_test.go ma2754/src/
python3 ma2754/harness.py ma2750/full_group_churn_test.go ma2754/src/healthy_control_test.go
gofmt -w ma2754/src/healthy_control_test.go
python3 ma2754/generate.py "$owner" ma2754/tmp/unstamped.go
gofmt -w ma2754/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2754/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2754/raw/engine.blob ]] || [[ "$(git hash-object ma2754/src/zeros3.go)" != "$(cat ma2754/raw/engine.blob)" ]];then
 cp ma2754/tmp/unstamped.go ma2754/src/zeros3.go
 rm -f ma2754/raw/stamp.log.stamp.sha256
 (cd ma2754/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2754/src/zeros3.go >ma2754/raw/engine.blob
fi
python3 - "$owner" ma2754/tmp/unstamped.go ma2754/src/zeros3.go <<'PY' >ma2754/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2754/src/zeros3.go || [[ $? == 1 ]]) >ma2754/sealed-avoid-full-group-rewrite.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2754/sealed-avoid-full-group-rewrite.patch >ma2754/raw/reapply.log
cmp "$tmp/zeros3.go" ma2754/src/zeros3.go
cd ma2754/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed)|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
for shape in dense default growth tomb;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2754_SHAPE="$shape" MA2754_ARM=clean MA2754_PAIR=clean go test -short -v -run '^TestMA2754FullyLiveGroupChurn$' -count=1 -timeout=130s
done
grep -q 'bytes_copied=0 groups_compacted=0' ../raw/shape-default.log
grep -q 'bytes_copied=0 groups_compacted=0' ../raw/shape-dense.log
grep -q 'sha256=58f70c9380273f42f98440033b47c7b29a7612e1943a8b115f7949c97d5e66f2' ../raw/shape-default.log
grep -q 'sha256=5ce27158e34decde14049559f0e25a1de7f7c53db69b29071f52e090e55f1a4e' ../raw/shape-growth.log
grep -q 'sha256=143c39ac3d712d523812bba4a8d5b782e330fa85c850fa641e896b45385923d1' ../raw/shape-tomb.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=250s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
