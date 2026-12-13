#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2717/run.exit || exit 0
for n in 2705 2709 2712 2713;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2717/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
base="$r/ma2705/src";sealed="$base/zeros3.go";test "$(git hash-object "$sealed")" = c0384497b24ef7e1b7c8ce029e976dab1ad9135a
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export MA2698_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2698_CMAKE_B="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export LR790_CURL_0="$r/lr735/fixture/curl-8.23.0.tar.gz" LR790_CURL_1="$r/lr735/fixture/curl-8.24.0.tar.gz"
export LR790_CMAKE_0="$MA2698_CMAKE" LR790_CMAKE_1="$MA2698_CMAKE_B"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2717/src/;done
cp ma2709/{group_scratch,stock_groups}_test.go ma2712/{sequence_reuse,stock_plan}_test.go ma2713/{read_ring,stock_run}_test.go ma2717/src/
cp "$sealed" ma2717/tmp/prestamp.go
: >ma2717/raw/patch-order.txt
for p in ma2709/reuse-whole-verification-group-scratch.patch ma2712/inplace-verification-reference-buffer.patch ma2713/bounded-unique-verification-read-results.patch;do
 printf '=== %s ===\n' "$p" >>ma2717/raw/patch-order.txt
 patch --batch --forward --fuzz=0 ma2717/tmp/prestamp.go <"$p" >>ma2717/raw/patch-order.txt
 git hash-object ma2717/tmp/prestamp.go >>ma2717/raw/patch-order.txt
done
test "$(git hash-object ma2717/tmp/prestamp.go)" = db9e860c00b5193aadbaae47d66cacf2b85db5e7
gofmt -w ma2717/tmp/prestamp.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$sealed" ma2717/tmp/prestamp.go);$GOMAXPROCS"
if [[ ! -s ma2717/raw/engine.blob ]] || [[ "$(git hash-object ma2717/src/zeros3.go)" != "$(cat ma2717/raw/engine.blob)" ]];then
 cp ma2717/tmp/prestamp.go ma2717/src/zeros3.go
 rm -f ma2717/raw/stamp.log.stamp.sha256
 (cd ma2717/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=230s)
 git hash-object ma2717/src/zeros3.go >ma2717/raw/engine.blob
fi
python3 - "$sealed" ma2717/tmp/prestamp.go ma2717/src/zeros3.go <<'PY' >ma2717/raw/generated.json
import re,sys,json
from pathlib import Path
orig,a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,k):
    return s.split("// BEGIN "+k+"\n",1)[1].split("\n// END "+k,1)[0]
assert block(orig,"rgProducerSums")==block(a,"rgProducerSums")==block(b,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$sealed" ma2717/src/zeros3.go || [[ $? == 1 ]]) >ma2717/bounded-whole-verification-bookkeeping.patch
cp "$sealed" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2717/bounded-whole-verification-bookkeeping.patch;cmp "$tmp/zeros3.go" ma2717/src/zeros3.go
cd ma2717/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go {native_heaps,actual_verify,group_scratch,stock_groups,sequence_reuse,stock_plan,read_ring,stock_run,zeros3_df87,zeros3_df88}_test.go "$LR790_CURL_0" "$LR790_CURL_1" "$LR790_CMAKE_0" "$LR790_CMAKE_1")"
tests='^(TestDF45ProducerIdentity|TestDF87WholePlanCoversEveryReference|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan|TestMA2705ExactNextUseTraces|TestMA2705ActualVerificationSchedules|TestMA2709GroupingScratchExact|TestMA2712SequenceReuseExact|TestMA2713UniqueReadRingExact)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=260s
tests='^(TestDF45ProducerIdentity|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan|TestMA2709GroupingScratchExact|TestMA2712SequenceReuseExact|TestMA2713UniqueReadRingExact)$'
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=275s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
