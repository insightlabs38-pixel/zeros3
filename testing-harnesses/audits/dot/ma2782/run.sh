#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..360};do
 if [[ -f ma2781/run.exit ]] || grep -q 'phase .* exited' ma2781/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2782/run.exit || exit 0
test "$(cat ma2781/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2782/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2782/src/;done
cp ma2761/small_pin_holdout_test.go ma2765/signed_shared_test.go ma2772/full_verify_history_test.go ma2778/seal_compare_test.go ma2781/both/{group_helper_test.go,verify_extent_test.go,record_group_append_test.go} ma2782/src/
python3 ma2781/generate.py ma2775/src/zeros3.go ma2778/src/zeros3.go ma2782/tmp/unstamped.go
gofmt -w ma2782/tmp/unstamped.go
cmp ma2782/tmp/unstamped.go ma2781/both/zeros3.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2782/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2782/raw/engine.blob ]] || [[ "$(git hash-object ma2782/src/zeros3.go)" != "$(cat ma2782/raw/engine.blob)" ]];then
 cp ma2782/tmp/unstamped.go ma2782/src/zeros3.go
 rm -f ma2782/raw/stamp.log.stamp.sha256
 (cd ma2782/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2782/src/zeros3.go >ma2782/raw/engine.blob
fi
python3 - "$owner" ma2782/tmp/unstamped.go ma2782/src/zeros3.go <<'PY' >ma2782/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2782/src/zeros3.go || [[ $? == 1 ]]) >ma2782/sealed-group-verify-extents-and-seals.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2782/sealed-group-verify-extents-and-seals.patch >ma2782/raw/reapply.log
cmp "$tmp/zeros3.go" ma2782/src/zeros3.go
cd ma2782/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed|CrossProcess)|TestDF45ProducerIdentity|TestMA2765SignedSharedRefresh'
export MA2765_FIXTURE="$r/ma2761/tmp/fixture"
test -f "$MA2765_FIXTURE/.ma2761-ready"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$r/ma2761/raw/input-group-inventory.txt")"
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
grep -q '288 exact signed responses, 96 observed new records' ../raw/focus.log
export MA2772_FIXTURE="$r/ma2772/tmp/fixture" MA2766_MODE=clean MA2772_PAIR=clean
test -f "$MA2772_FIXTURE/.ma2772-ready"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$r/ma2772/raw/frozen-group.sha256")"
run_phase history ../raw/history.log go test -short -v -run '^TestMA2772WholeVerifyHistory$' -count=1 -timeout=160s
grep -q 'sha256=fc513347301cc328a1f0c9f29c7e65d1a6c6c035a178200ec11de8b5eb5d1dff' ../raw/history.log
export MA2778_SEALS="$MA2772_FIXTURE"
run_phase seal-compare ../raw/seal-compare.log go test -short -v -run '^TestMA2778LiveSealComparison$' -count=1 -timeout=140s
grep -q 'checked=12 existing valid seals' ../raw/seal-compare.log
run_phase light ../raw/light.log env MA2766_SHAPE=release MA2766_FIXTURE="$r/ma2755/tmp/fixture-release/store" MA2766_MODE=clean MA2766_PAIR=sealed go test -short -v -run '^TestMA2766VerifyGroupedExtents$' -count=1 -timeout=170s
grep -q 'report_sha=bbb0fafcccadca3c974e91f8e56868908525229ffbe8b7f1b97e15f7834b816d' ../raw/light.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core|TestMA2772WholeVerifyHistory|TestMA2778LiveSealComparison)$" -count=1 -timeout=280s
grep -q '288 exact signed responses, 96 observed new records' ../raw/race.log
grep -q 'sha256=fc513347301cc328a1f0c9f29c7e65d1a6c6c035a178200ec11de8b5eb5d1dff' ../raw/race.log
grep -q 'checked=12 existing valid seals' ../raw/race.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
