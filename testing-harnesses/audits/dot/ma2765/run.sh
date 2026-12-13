#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..380};do
 if [[ -f ma2764/run.exit ]] || grep -q 'phase .* exited' ma2764/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2765/run.exit || exit 0
test "$(cat ma2763/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2765/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2765/src/;done
cp ma2744/record_group_append_test.go ma2761/small_pin_holdout_test.go ma2765/signed_shared_test.go ma2765/src/
python3 ma2765/qualification_harness.py ma2763/tail_refresh_test.go ma2765/src/sealed_tail_test.go
gofmt -w ma2765/src/sealed_tail_test.go
python3 ma2765/generate.py "$owner" ma2765/tmp/unstamped.go
gofmt -w ma2765/tmp/unstamped.go
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2765/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2765/raw/engine.blob ]] || [[ "$(git hash-object ma2765/src/zeros3.go)" != "$(cat ma2765/raw/engine.blob)" ]];then
 cp ma2765/tmp/unstamped.go ma2765/src/zeros3.go
 rm -f ma2765/raw/stamp.log.stamp.sha256
 (cd ma2765/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2765/src/zeros3.go >ma2765/raw/engine.blob
fi
python3 - "$owner" ma2765/tmp/unstamped.go ma2765/src/zeros3.go <<'PY' >ma2765/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2765/src/zeros3.go || [[ $? == 1 ]]) >ma2765/sealed-append-suffix-refresh.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2765/sealed-append-suffix-refresh.patch >ma2765/raw/reapply.log
cmp "$tmp/zeros3.go" ma2765/src/zeros3.go
cd ma2765/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestB9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|ActiveGroupReclaimed|CrossProcess)|TestDF45ProducerIdentity|TestMA2765(ScanWindowOffsets|SignedSharedRefresh)'
export MA2765_FIXTURE="$r/ma2761/tmp/fixture"
test -f "$MA2765_FIXTURE/.ma2761-ready"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$r/ma2761/raw/input-group-inventory.txt")"
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=275s
grep -q '288 exact signed responses, 96 observed new records' ../raw/focus.log
for shape in single small wide-batch;do
 run_phase "shape-$shape" "../raw/shape-$shape.log" env MA2765_SHAPE="$shape" MA2765_ARM=clean MA2765_PAIR=clean go test -short -v -run '^TestMA2765SharedReaderAppendTail$' -count=1 -timeout=130s
done
grep -q 'loc_sha=2d5c8ca6c09455ad466231176fa96adc2d43825951f9b98122192685f934f220 disk_sha=5ad1b0c386c9b4e9bf7c93584ee0def77ed0e28a422ad1068a84c87839fdac44' ../raw/shape-single.log
grep -q 'loc_sha=5ce04dd01e5dde78a442a2c5b822f5d31462dea1f4c597d659f869e1c4236a47 disk_sha=8201005ac731504510d1499972b6fa1f9dde3e3863be676963eccaff5562e33d' ../raw/shape-small.log
grep -q 'loc_sha=90b021ea1a8cb23cf2e30972edbcbe7f7ce19fe90f29c2140701b5aa00247563 disk_sha=12fbb4a6e16a27355595f8bab50b5966ff68aa26ec64ba4c1642b4ae2d45660e' ../raw/shape-wide-batch.log
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=250s
grep -q '288 exact signed responses, 96 observed new records' ../raw/race.log
run_phase crash-matrix ../raw/crash-matrix.log go test -v -run '^TestB9CrashMatrix$' -count=1 -timeout=260s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
