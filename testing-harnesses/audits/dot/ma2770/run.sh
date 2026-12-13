#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..410};do
 [[ ! -f ma2765/run.exit ]] || break
 if grep -Eq 'phase .* exited|FAILED' ma2765/driver.log 2>/dev/null;then exit 1;fi
 sleep 8
done
for n in 2755 2762 2765;do test "$(cat "ma$n/run.exit")" = 0;done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2770/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2770/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cp ma2755/raw/input-archives.sha256 ma2770/raw/input-archives.sha256
for variant in owner combined;do
 for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2770/$variant/";done
 cp ma2755/object_maintenance_test.go ma2761/small_pin_holdout_test.go "ma2770/$variant/"
done
cp ma2765/signed_shared_test.go ma2770/combined/
cp ma2744/record_group_append_test.go ma2757/projection_test.go ma2770/combined/
python3 ma2765/qualification_harness.py ma2763/tail_refresh_test.go ma2770/combined/exact_tail_test.go
gofmt -w ma2770/combined/exact_tail_test.go
cp "$owner" ma2770/owner/zeros3.go
python3 ma2770/compose.py "$owner" ma2755/tmp/unstamped.go ma2762/tmp/inventory-unstamped.go ma2762/tmp/regroup-unstamped.go ma2765/tmp/unstamped.go ma2770/tmp/unstamped.go
gofmt -w ma2770/tmp/unstamped.go
test "$(git hash-object ma2770/tmp/unstamped.go)" = c13055544fea7157b5188f391bf4e5f6568c5e26
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2770/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2770/raw/engine.blob ]] || [[ "$(git hash-object ma2770/combined/zeros3.go)" != "$(cat ma2770/raw/engine.blob)" ]];then
 cp ma2770/tmp/unstamped.go ma2770/combined/zeros3.go
 rm -f ma2770/raw/stamp.log.stamp.sha256
 (cd ma2770/combined; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2770/combined/zeros3.go >ma2770/raw/engine.blob
fi
python3 - "$owner" ma2770/tmp/unstamped.go ma2770/combined/zeros3.go <<'PY' >ma2770/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2770/combined/zeros3.go || [[ $? == 1 ]]) >ma2770/sealed-authority-group-shared-refresh.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2770/sealed-authority-group-shared-refresh.patch >ma2770/raw/reapply.log
cmp "$tmp/zeros3.go" ma2770/combined/zeros3.go
for variant in owner combined;do
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2770/$variant/*.go);$GOMAXPROCS"
 (cd "ma2770/$variant";run_phase "$variant-build" "../raw/$variant-build.log" go test -c -o "../tmp/$variant-runner" .)
done
sha256sum ma2770/tmp/{owner,combined}-runner >ma2770/raw/runner.sha256
for shape in history release;do
 test -f "ma2755/tmp/fixture-$shape/.ma2755-ready"
done
test -f ma2761/tmp/fixture/.ma2761-ready
sha256sum -c ma2755/raw/expected-inventories.sha256 >ma2770/raw/input-check.log
cp ma2755/raw/expected-inventories.sha256 ma2770/raw/expected-inventories.sha256
cp ma2761/raw/input-group-inventory.txt ma2770/raw/input-group-inventory.txt
(cd ma2761/tmp/fixture; sha256sum -c "$r/ma2770/raw/input-group-inventory.txt") >>ma2770/raw/input-check.log
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2770/raw/{runner.sha256,expected-inventories.sha256,input-archives.sha256} ma2770/run.sh)"
run_phase paired ma2770/raw/paired.log bash -c '
 set -euo pipefail
 for shape in history release;do
  for p in {0..5};do
   if ((p%2==0));then variants=(owner combined);else variants=(combined owner);fi
   for arm in "${variants[@]}";do
    env MA2755_FIXTURE="$PWD/ma2755/tmp/fixture-$shape" MA2755_ARM="$arm" MA2755_PAIR="$p" MA2755_SHAPE="$shape" ma2770/tmp/"$arm"-runner -test.v -test.run "^TestMA2755ObjectMaintenance$" -test.timeout=180s
   done
  done
 done
 '
cd ma2770/combined
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go ../raw/input-group-inventory.txt)"
export MA2765_FIXTURE="$r/ma2761/tmp/fixture"
run_phase signed ../raw/signed.log ../tmp/combined-runner -test.v -test.run '^TestMA2765SignedSharedRefresh$' -test.timeout=150s
grep -q '288 exact signed responses' ../raw/signed.log
for mode in live retire;do
 run_phase "pins-$mode" "../raw/pins-$mode.log" env MA2761_FIXTURE="$MA2765_FIXTURE" MA2761_PAIR=combined MA2761_SHAPE="$mode" MA2761_ARM=guard ../tmp/combined-runner -test.v -test.run '^TestMA2761ActualPinMaintenance$' -test.timeout=150s
done
grep -q 'copied=0 moved_groups=0 dropped=0 groups=9 group_bytes=195128 retained=1536 signed=42' ../raw/pins-live.log
grep -q 'copied=121260 moved_groups=10 dropped=308 groups=8 group_bytes=159835 retained=1228 signed=33' ../raw/pins-retire.log
for shape in single small wide-batch;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2765_SHAPE="$shape" MA2765_ARM=combined MA2765_PAIR=combined ../tmp/combined-runner -test.v -test.run '^TestMA2765SharedReaderAppendTail$' -test.timeout=140s
done
grep -q 'disk_sha=5ad1b0c386c9b4e9bf7c93584ee0def77ed0e28a422ad1068a84c87839fdac44' ../raw/shape-single.log
grep -q 'disk_sha=8201005ac731504510d1499972b6fa1f9dde3e3863be676963eccaff5562e33d' ../raw/shape-small.log
grep -q 'disk_sha=12fbb4a6e16a27355595f8bab50b5966ff68aa26ec64ba4c1642b4ae2d45660e' ../raw/shape-wide-batch.log
run_phase race ../raw/race.log go test -race -short -v -run '^(TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed|CrossProcess)|TestDF45ProducerIdentity|TestMA2765(ScanWindowOffsets|SignedSharedRefresh))$' -count=1 -timeout=275s
grep -q '288 exact signed responses' ../raw/race.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
