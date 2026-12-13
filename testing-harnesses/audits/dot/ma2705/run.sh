#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2705/run.exit || exit 0
for n in 2682 2698;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2682/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = f49307ea8eff969b10a2042093dfc12e7f6a265d
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2705/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2698_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2698_CMAKE_B="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export LR790_CURL_0="$r/lr735/fixture/curl-8.23.0.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
export LR790_CMAKE_0="$MA2698_CMAKE" LR790_CMAKE_1="$MA2698_CMAKE_B"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2705/src/;done
python3 ma2705/generate.py "$source" ma2698/src/plan.go ma2698/heaps_test.go lr790/real_policy_test.go ma2705/tmp/prestamp.go ma2705/native_heaps_test.go ma2705/actual_verify_test.go
gofmt -w ma2705/tmp/prestamp.go ma2705/{native_heaps_test.go,actual_verify_test.go}
cp ma2705/{native_heaps_test.go,actual_verify_test.go} ma2705/src/
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$source" ma2705/tmp/prestamp.go);$GOMAXPROCS"
if [ ! -s ma2705/raw/engine.blob ] || [ "$(git hash-object ma2705/src/zeros3.go)" != "$(cat ma2705/raw/engine.blob)" ];then
 cp ma2705/tmp/prestamp.go ma2705/src/zeros3.go
 rm -f ma2705/raw/stamp.log.stamp.sha256
 (cd ma2705/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=210s)
 git hash-object ma2705/src/zeros3.go >ma2705/raw/engine.blob
fi
python3 - "$source" ma2705/tmp/prestamp.go ma2705/src/zeros3.go <<'PY' >ma2705/raw/generated.json
import re,sys,json
from pathlib import Path
owner,a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,key):
    return s.split("// BEGIN "+key+"\n",1)[1].split("\n// END "+key,1)[0]
assert block(a,"rgProducerSums")==block(b,"rgProducerSums")==block(owner,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2705/src/zeros3.go || [[ $? == 1 ]]) >ma2705/bounded-whole-verification-heap.patch
cp "$source" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2705/bounded-whole-verification-heap.patch;cmp "$tmp/zeros3.go" ma2705/src/zeros3.go
cd ma2705/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go {native_heaps,actual_verify,zeros3_df87,zeros3_df88}_test.go "$LR790_CURL_0" "$LR790_CURL_1" "$LR790_CMAKE_0" "$LR790_CMAKE_1")"
tests='^(TestMA2705ExactNextUseTraces|TestMA2705ActualVerificationSchedules|TestDF87WholePlanCoversEveryReference|TestDF88WholeWindowsEqualOnePlan|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=240s
tests='^(TestMA2705ExactNextUseTraces|TestDF87WholePlanCoversEveryReference|TestDF88WholeWindowsEqualOnePlan|TestDF45ProducerIdentity)$'
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=235s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
