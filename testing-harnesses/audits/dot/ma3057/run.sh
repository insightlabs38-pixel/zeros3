#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3057/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3057/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
old="$r/ma2967/upstream/zeros3.go"
bash ma3044/upstream-overlay.sh
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3057/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma3057/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma3057/src/zeros3.go
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2967/upstream/$f" "ma3057/src/$f";fi
done <ma2967/upstream-root.git-blobs
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma3044/upstream/$f" "ma3057/src/$f";fi
done <ma3044/upstream-root.git-blobs
grep -q 'MA3052 exact envelopes=8, reset-active shapes=4' ma3052/raw/compact.log
python3 ma3052/apply.py "$owner" ma3057/tmp/experiment.go
gofmt -w ma3057/tmp/experiment.go
python3 ma3057/clean.py ma3057/tmp/experiment.go ma3057/tmp/unstamped.go
cp ma3057/dict_test.go ma3057/src/
gofmt -w ma3057/tmp/unstamped.go ma3057/src/dict_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3057/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3057/raw/engine.blob ]] || [[ "$(git hash-object ma3057/src/zeros3.go)" != "$(cat ma3057/raw/engine.blob)" ]];then
 cp ma3057/tmp/unstamped.go ma3057/src/zeros3.go
 rm -f ma3057/raw/stamp.log.stamp.sha256
 (cd ma3057/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3057/src/zeros3.go >ma3057/raw/engine.blob
fi
python3 - "$owner" ma3057/tmp/unstamped.go ma3057/src/zeros3.go <<'PY' >ma3057/raw/generated.json
import json,re,sys
from pathlib import Path
owner,a,b=[Path(x).read_text() for x in sys.argv[1:]]
def body(s):
 s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
 return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def block(s,k):
 return s.split("// BEGIN "+k+"\n",1)[1].split("\n// END "+k,1)[0]
assert body(a)==body(b) and block(a,"rgProducerSums")==block(owner,"rgProducerSums")
source=block(owner,"rgProducerSums");changed=block(b,"rgProducerSums")
parse=lambda x:{line.split("'")[1]:line.split(chr(34))[1] for line in x.splitlines() if line.lstrip().startswith("'")}
l,r=parse(source),parse(changed)
assert l.keys()==r.keys() and len(l)>5
changes=sorted(k for k in l if l[k]!=r[k])
print(json.dumps({"changed_producer_closures":changes,"only_generated_regions_changed":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3057/src/zeros3.go || [[ $? == 1 ]]) >ma3057/sealed-df94-same-dictionary-writer-reuse.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3057/sealed-df94-same-dictionary-writer-reuse.patch >ma3057/raw/reapply.log
cmp "$tmp/zeros3.go" ma3057/src/zeros3.go
cd ma3057/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go dict_test.go zeros3_df94_test.go)"
core='TestMA3057ExactResetStreams|TestDF16DefaultEnvelopeUnchanged|TestDF16PrimedRoundTrip|TestDF16PrimedRejectsCorruption|TestDF16FeatureFence|TestDF16NativePrimedLifecycle|TestDF16TransferTierRepair|TestDF25ResidualRoundTrip|TestDF25ResidualNeverLarger|TestDF25NativeLifecycle|TestDF81LayoutCopiesMatchDecode|TestDF81LeanDeterministic|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=650s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=850s
for log in ../raw/{focus,race}.log;do
 grep 'MA3057 exact seeded streams=25' "$log"
 grep '^--- PASS: TestDF16PrimedRoundTrip' "$log"
 grep '^--- PASS: TestDF16NativePrimedLifecycle' "$log"
 grep '^--- PASS: TestDF25ResidualRoundTrip' "$log"
 grep '^--- PASS: TestDF81LayoutCopiesMatchDecode' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
