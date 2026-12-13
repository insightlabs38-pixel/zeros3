#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2704/run.exit || exit 0
for n in 2695 2696;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2695/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = 4e6eadca4ee26da3bcfb4db32ded0bfef61ebbe4
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2704/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2689_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2696_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
export MA2681_DENSE="$r/ma2676/tmp/build-amd64" ZEROS3_TEST_PRE_FB16="$r/ma2681/tmp/pre-fb16"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2704/src/;done
cp "$source" ma2704/tmp/prestamp.go
patch --batch --forward --fuzz=0 ma2704/tmp/prestamp.go <ma2696/projection-append-small-multisets.patch
test "$(git hash-object ma2704/tmp/prestamp.go)" = 6030ef0192be238c2b0a530ef01dfd917537c69c
cp ma2696/{old_hint_positions_test.go,hint_positions_test.go} ma2704/src/
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$source" ma2704/tmp/prestamp.go);$GOMAXPROCS"
if [ ! -s ma2704/raw/engine.blob ] || [ "$(git hash-object ma2704/src/zeros3.go)" != "$(cat ma2704/raw/engine.blob)" ];then
 cp ma2704/tmp/prestamp.go ma2704/src/zeros3.go
 rm -f ma2704/raw/stamp.log.stamp.sha256
 (cd ma2704/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=210s)
 git hash-object ma2704/src/zeros3.go >ma2704/raw/engine.blob
fi
python3 - "$source" ma2704/tmp/prestamp.go ma2704/src/zeros3.go <<'PY' >ma2704/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2704/src/zeros3.go || [[ $? == 1 ]]) >ma2704/cold-and-small-leaf-projection-add-on.patch
cp "$source" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2704/cold-and-small-leaf-projection-add-on.patch;cmp "$tmp/zeros3.go" ma2704/src/zeros3.go
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2704/src/{zeros3.go,cold_native_test.go,stock_build_projection_test.go,cold_variants_test.go,old_hint_positions_test.go,hint_positions_test.go,zeros3_fb16_projection_test.go} "$MA2689_CMAKE" "$MA2681_DENSE" "$ZEROS3_TEST_PRE_FB16")"
cd ma2704/src
tests='^(TestMA2689ProjectionColdBuildExact|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer|TestFB16SignedProjectionReplication|TestFB16ProjectionRandomized|TestDF45ProducerIdentity|TestMA2696HintMultisetsAndOrderingExact)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=190s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=190s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
