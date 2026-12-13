#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..160};do
 [[ ! -f ma2742/run.exit ]] || break
 if grep -Eq 'phase .* exited [1-9]|FAILED' ma2742/driver.log;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2743/run.exit || exit 0
test "$(cat ma2740/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";hint="$r/ma2738/src/zeros3.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$hint")" = "$(cat ma2738/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2743/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2743/src/;done
cp ma2738/pack_id_test.go ma2743/src/
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$hint");$GOMAXPROCS"
if [[ ! -s ma2743/raw/engine.blob ]] || [[ "$(git hash-object ma2743/src/zeros3.go)" != "$(cat ma2743/raw/engine.blob)" ]];then
 cp "$hint" ma2743/src/zeros3.go
 rm -f ma2743/raw/stamp.log.stamp.sha256
 (cd ma2743/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2743/src/zeros3.go >ma2743/raw/engine.blob
fi
python3 - "$owner" "$hint" ma2743/src/zeros3.go <<'PY' >ma2743/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2743/src/zeros3.go || [[ $? == 1 ]]) >ma2743/sealed-immutable-pack-prefix-filter.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2743/sealed-immutable-pack-prefix-filter.patch >ma2743/raw/reapply.log
cmp "$tmp/zeros3.go" ma2743/src/zeros3.go
python3 ma2743/extract_hint.py ma2743/src/zeros3.go ma2743/fuzz/hint.go
cp ma2743/fuzz_hint_test.go ma2743/fuzz/
printf 'module prefixfuzz\ngo 1.27.0\n' >ma2743/fuzz/go.mod
gofmt -w ma2743/fuzz/*.go
( cd ma2743/fuzz
  AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
  run_phase fuzz ../raw/fuzz.log go test -run '^$' -fuzz '^FuzzMA2743HintExactMembership$' -parallel=2 -fuzztime=20s -timeout=120s
)
cd ma2743/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go)"
core='TestMA2738(PackHintTransitions|NativeManyPackPublication)|TestDF45ProducerIdentity|TestB4(InFlightPutAcrossPass|OldReadersSurviveRetirement)|TestP3_SharedOpenerFindsSegmentDuringSeal|TestDF67AdoptedSegmentSeals'
tests="^($core|TestMA2738PackHintExact|TestDirectPack_ConcurrentPutsAndIdenticalDuplicates|TestSigV4_ValidSignedRequestsAcrossRawPathShapes)$"
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=275s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=275s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
