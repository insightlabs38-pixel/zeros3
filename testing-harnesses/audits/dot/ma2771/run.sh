#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..360};do
 if [[ -f ma2766/run.exit ]] || grep -q 'phase .* exited' ma2766/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2771/run.exit || exit 0
test "$(cat ma2769/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2771/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2771/src/;done
cp ma2744/record_group_append_test.go ma2761/small_pin_holdout_test.go ma2765/signed_shared_test.go ma2764/seal_scratch_test.go ma2771/src/
python3 ma2771/generate.py "$owner" ma2771/tmp/unstamped.go
gofmt -w ma2771/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2771/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2771/raw/engine.blob ]] || [[ "$(git hash-object ma2771/src/zeros3.go)" != "$(cat ma2771/raw/engine.blob)" ]];then
 cp ma2771/tmp/unstamped.go ma2771/src/zeros3.go
 rm -f ma2771/raw/stamp.log.stamp.sha256
 (cd ma2771/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2771/src/zeros3.go >ma2771/raw/engine.blob
fi
python3 - "$owner" ma2771/tmp/unstamped.go ma2771/src/zeros3.go <<'PY' >ma2771/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2771/src/zeros3.go || [[ $? == 1 ]]) >ma2771/sealed-combined-seal-reload.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2771/sealed-combined-seal-reload.patch >ma2771/raw/reapply.log
cmp "$tmp/zeros3.go" ma2771/src/zeros3.go
cd ma2771/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed|CrossProcess)|TestDF45ProducerIdentity|TestMA2765SignedSharedRefresh'
export MA2765_FIXTURE="$r/ma2761/tmp/fixture"
test -f "$MA2765_FIXTURE/.ma2761-ready"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$r/ma2761/raw/input-group-inventory.txt")"
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
grep -q '288 exact signed responses, 96 observed new records' ../raw/focus.log
for shape in tiny wide default;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2764_SHAPE="$shape" MA2764_MODE=clean MA2764_PAIR=clean go test -short -v -run '^TestMA2764ReloadSealedGroups$' -count=1 -timeout=130s
done
grep -q 'sha256=d6ac2588642f3135357a77f53d05e34aa27ba11a52facaa48feeeb1c9bb46df4' ../raw/shape-tiny.log
grep -q 'sha256=f8592657bc97b8752e3d4b6287a44b62be0072d304d4655fe8468ff720f1059e' ../raw/shape-wide.log
grep -q 'sha256=a9b5395f959d61dde2a230b86b8169a3551ee98a18908d55ad261232d65224f3' ../raw/shape-default.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=250s
grep -q '288 exact signed responses, 96 observed new records' ../raw/race.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
