#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test -d ma2885/tmp/native-authority-groups || MA2885_SEED_ONLY=1 bash ma2885/run.sh
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2962/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2962/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2884/upstream-overlay.sh
owner="$r/ma2884/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2962/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma2962/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma2962/src/zeros3.go
grep -q 'MA2959 complete signed=192' ma2959/raw/compact.log
cp "$owner" ma2962/tmp/scratch.go
patch --batch --fuzz=0 ma2962/tmp/scratch.go <ma2951/sealed-df91-regroup-read-scratch.patch
test "$(git hash-object ma2962/tmp/scratch.go)" = "$(cat ma2951/raw/engine.blob)"
python3 ma2959/apply.py ma2962/tmp/scratch.go ma2962/tmp/prototype.go
python3 ma2962/clean.py ma2962/tmp/scratch.go ma2962/tmp/prototype.go ma2962/tmp/unstamped.go
cp ma2951/compact_test.go ma2962/src/
cp ma2948/compact_test.go ma2962/src/abrupt_test.go
cp ma2962/owning_test.go ma2962/src/
python3 - ma2962/tmp/prototype.go ma2962/src/old_decoder_test.go <<'GO_TEST'
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func ma2959OriginalDecode("),s.index("// ---- store-level state",s.index("func ma2959OriginalDecode("))
prefix="""package main
import ("encoding/binary"; "fmt"; "hash/crc32")
"""
Path(sys.argv[2]).write_text(prefix+s[a:b].replace("ma2959OriginalDecode","ma2962OriginalDecode",1))
GO_TEST

gofmt -w ma2962/tmp/unstamped.go ma2962/src/{compact,abrupt}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2962/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2962/raw/engine.blob ]] || [[ "$(git hash-object ma2962/src/zeros3.go)" != "$(cat ma2962/raw/engine.blob)" ]];then
 cp ma2962/tmp/unstamped.go ma2962/src/zeros3.go
 rm -f ma2962/raw/stamp.log.stamp.sha256
 (cd ma2962/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2962/src/zeros3.go >ma2962/raw/engine.blob
fi
python3 - "$owner" ma2962/tmp/unstamped.go ma2962/src/zeros3.go <<'PY' >ma2962/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2962/src/zeros3.go || [[ $? == 1 ]]) >ma2962/sealed-df91-regroup-validation.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2962/sealed-df91-regroup-validation.patch >ma2962/raw/reapply.log
cmp "$tmp/zeros3.go" ma2962/src/zeros3.go
cd ma2962/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go compact_test.go abrupt_test.go owning_test.go old_decoder_test.go)"
core='TestMA2951BoundedLegacyReads|TestMA2948AbruptRegroup|TestB9MixedLegacyAndGrouped|TestB9GroupFaults|TestB9CrossProcess|TestB9ConcurrentGrouped|TestB8RecordShape|TestAuthorityDeltaLifecycleAndReclaim|TestAuthorityRepFormAcrossStructuralKinds|TestMA2962OwningDecoder|TestDF45ProducerIdentity|TestDF91GroupedDefault'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=390s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=680s
for log in ../raw/{focus,race}.log;do
 grep 'MA2951 complete signed=48' "$log"
 grep 'MA2948 complete signed=96' "$log"
 grep 'MA2962 owning exact three widths' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
