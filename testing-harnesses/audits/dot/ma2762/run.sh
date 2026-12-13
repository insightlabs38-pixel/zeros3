#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..220};do
 if [[ -f ma2761/run.exit ]] || grep -q 'phase .* exited' ma2761/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2762/run.exit || exit 0
test "$(cat ma2757/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2762/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for a in owner inventory regroup;do
 mkdir -p "ma2762/$a" "ma2762/raw/$a"
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2762/$a/";done
 cp ma2757/projection_test.go ma2744/record_group_append_test.go ma2762/concurrent_inventory_test.go "ma2762/$a/"
 if [[ "$a" == owner ]];then
  cp "$owner" "ma2762/$a/zeros3.go"
 else
  python3 ma2762/generate.py "$owner" "$a" "ma2762/tmp/$a-unstamped.go"
  gofmt -w "ma2762/tmp/$a-unstamped.go"
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "ma2762/tmp/$a-unstamped.go")"
  if [[ ! -s "ma2762/raw/$a/engine.blob" ]] || [[ "$(git hash-object "ma2762/$a/zeros3.go")" != "$(cat "ma2762/raw/$a/engine.blob")" ]];then
   cp "ma2762/tmp/$a-unstamped.go" "ma2762/$a/zeros3.go"
   rm -f "ma2762/raw/$a/stamp.log.stamp.sha256"
   (cd "ma2762/$a"; python3 "$map" zeros3.go; run_phase stamp "../raw/$a/stamp.log" env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
   git hash-object "ma2762/$a/zeros3.go" >"ma2762/raw/$a/engine.blob"
  fi
  python3 - "$owner" "ma2762/tmp/$a-unstamped.go" "ma2762/$a/zeros3.go" <<'PY' >"ma2762/raw/$a/generated.json"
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
  (diff -u --label a/zeros3.go --label b/zeros3.go "$owner" "ma2762/$a/zeros3.go" || [[ $? == 1 ]]) >"ma2762/sealed-$a.patch"
  cp "$owner" "$tmp/zeros3.go"
  patch --batch --fuzz=0 "$tmp/zeros3.go" <"ma2762/sealed-$a.patch" >"ma2762/raw/$a/reapply.log"
  cmp "$tmp/zeros3.go" "ma2762/$a/zeros3.go"
 fi
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2762/"$a"/*.go);$GOMAXPROCS"
 (cd "ma2762/$a"; run_phase build "../raw/$a/build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2762/tmp/{owner,inventory,regroup}-runner >ma2762/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2762/raw/runner.sha256 ma2762/run.sh)"
run_phase paired ma2762/raw/paired.log bash -c '
 set -euo pipefail
 for i in {0..5};do
  if ((i%2==0));then arms=(owner inventory);else arms=(inventory owner);fi
  for arm in "${arms[@]}";do
   env MA2762_ARM="$arm" MA2762_PAIR="$i" ma2762/tmp/"$arm"-runner -test.v -test.run "^TestMA2762InventoryDuringPublication$" -test.timeout=150s
  done
 done'
for a in inventory regroup;do
 (
  cd "ma2762/$a"
  core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed)|TestDF45ProducerIdentity|TestMA2762InventoryDuringPublication'
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go);$GOMAXPROCS"
  for shape in pure mixed legacy;do
   run_phase "shape-$shape" "../raw/$a/shape-$shape.log" env MA2757_SHAPE="$shape" MA2757_ARM="$a" MA2757_PAIR=sealed "../tmp/$a-runner" -test.v -test.run '^TestMA2757RecordProjection$' -test.timeout=130s
  done
  grep -q 'sha256=f821ab4f17ca0e9a917f6a707feb6340325e9531f3b7f4b358e8a7ae47d9c3ba' "../raw/$a/shape-pure.log"
  grep -q 'sha256=b35a99a5572f46b641ff270e629006d34ab0986699877e3b5b01f4b18e8ebefd' "../raw/$a/shape-mixed.log"
  grep -q 'sha256=b56f6486f8a51cd9ce2bc3abb984368844efe07fbae7f6d7c4e736522540f84c' "../raw/$a/shape-legacy.log"
  run_phase race "../raw/$a/race.log" go test -race -short -v -run "^($core)$" -count=1 -timeout=275s
  for arch in amd64 arm64;do
   run_phase "linux-$arch" "../raw/$a/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/$a-build-$arch" zeros3.go
  done
  (file ../tmp/"$a"-build-{amd64,arm64};sha256sum ../tmp/"$a"-build-{amd64,arm64}) >"../raw/$a/build-artifacts.txt"
 )
done
printf '0\n' >ma2762/run.exit
