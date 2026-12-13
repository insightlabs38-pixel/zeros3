#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..190};do
 [[ ! -f ma2754/run.exit ]] || break
 if grep -Eq 'phase .* exited|FAILED' ma2754/driver.log 2>/dev/null;then exit 1;fi
 sleep 8
done
for n in 2748 2749 2754;do test "$(cat "ma$n/run.exit")" = 0;done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2755/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2755/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2755_ARCHIVE="$r/lr803/fixture"
sha256sum "$MA2755_ARCHIVE"/libarchive-3.8.{7,8,9}.tar.gz | sed "s|$r/||" >ma2755/raw/input-archives.sha256
for variant in owner combined;do
 for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2755/$variant/";done
 cp ma2755/object_maintenance_test.go "ma2755/$variant/"
done
cp "$owner" ma2755/owner/zeros3.go
python3 ma2748/generate.py "$owner" ma2755/tmp/append.go
python3 ma2749/generate.py ma2755/tmp/append.go ma2755/tmp/rewrite.go
python3 ma2754/generate.py ma2755/tmp/rewrite.go ma2755/tmp/unstamped.go
gofmt -w ma2755/{owner,combined}/object_maintenance_test.go ma2755/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2755/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2755/raw/engine.blob ]] || [[ "$(git hash-object ma2755/combined/zeros3.go)" != "$(cat ma2755/raw/engine.blob)" ]];then
 cp ma2755/tmp/unstamped.go ma2755/combined/zeros3.go
 rm -f ma2755/raw/stamp.log.stamp.sha256
 (cd ma2755/combined; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2755/combined/zeros3.go >ma2755/raw/engine.blob
fi
python3 - "$owner" ma2755/tmp/unstamped.go ma2755/combined/zeros3.go <<'PY' >ma2755/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2755/combined/zeros3.go || [[ $? == 1 ]]) >ma2755/sealed-authority-group-maintenance.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2755/sealed-authority-group-maintenance.patch >ma2755/raw/reapply.log
cmp "$tmp/zeros3.go" ma2755/combined/zeros3.go
for variant in owner combined;do
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2755/$variant/{zeros3.go,object_maintenance_test.go,zeros3_authority_test.go,zeros3_b9_test.go});$GOMAXPROCS"
 (cd "ma2755/$variant";run_phase "$variant-build" "../raw/$variant-build.log" go test -c -o "../tmp/$variant-runner" .)
done
sha256sum ma2755/tmp/{owner,combined}-runner >ma2755/raw/runner.sha256
for shape in history release;do
 f="ma2755/tmp/fixture-$shape"
 if [[ ! -f "$f/.ma2755-ready" ]];then
  if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
  rm -f "ma2755/raw/base-$shape.log.base-$shape.sha256"
  mkdir -p "$f"/store
  export AUDIT_INPUT_KEY="$(sha256sum ma2755/raw/input-archives.sha256 ma2755/tmp/owner-runner);$shape"
  run_phase "base-$shape" "ma2755/raw/base-$shape.log" env MA2755_BUILD="$r/$f" MA2755_SHAPE="$shape" ma2755/tmp/owner-runner     -test.v -test.run '^TestMA2755BuildObjectFixture$' -test.timeout=240s
  test -s "$f/expected.json"
  touch "$f/.ma2755-ready"
 fi
done
sha256sum ma2755/tmp/fixture-{history,release}/expected.json | sed "s|$r/||" >ma2755/raw/expected-inventories.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2755/raw/{runner.sha256,expected-inventories.sha256,input-archives.sha256} ma2755/run.sh)"
run_phase paired ma2755/raw/paired.log bash -c '
 set -euo pipefail
 for shape in history release;do
  for p in {0..5};do
   if ((p%2==0));then variants=(owner combined);else variants=(combined owner);fi
   for arm in "${variants[@]}";do
    env MA2755_FIXTURE="$PWD/ma2755/tmp/fixture-$shape" MA2755_ARM="$arm" MA2755_PAIR="$p" MA2755_SHAPE="$shape" ma2755/tmp/"$arm"-runner -test.v -test.run "^TestMA2755ObjectMaintenance$" -test.timeout=180s
   done
  done
 done
 '
cd ma2755/combined
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
run_phase race ../raw/race.log go test -race -short -v -run '^(TestB9(GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped)|TestDF45ProducerIdentity)$' -count=1 -timeout=250s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
