#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test -d ma2885/tmp/native-authority-groups || MA2885_SEED_ONLY=1 bash ma2885/run.sh
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2965/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2965/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2884/upstream-overlay.sh
owner="$r/ma2884/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2965/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma2965/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma2965/src/zeros3.go
test -d ma2885/tmp/native-authority-groups
grep -q 'MA2964 complete signed=192' ma2964/raw/compact.log
python3 - ma2964/raw/result.json <<'MA2965_GATE'
import json,sys
r=json.load(open(sys.argv[1]))
wide=r["comparisons"]["wide4096"]["both"]
small=r["comparisons"]["tiny2048"]["both"]
assert r["signed"]==192 and wide["alloc"]["paired_ratio"]<0.75
assert wide["alloc"]["candidate_lower"]==5 and wide["cpu"]["paired_ratio"]<=1.05
assert small["alloc"]["paired_ratio"]<=1.02
MA2965_GATE

for stage in ma2962 ma2963;do test -s "$stage/raw/build-artifacts.txt";done
test -s ma2952/raw/build-artifacts.txt
grep -q 'MA2962 owning exact three widths' ma2962/raw/byte-proof.txt
cp "$owner" ma2965/tmp/base.go
patch --batch --fuzz=0 ma2965/tmp/base.go <ma2952/sealed-df91-authority-performance-portfolio.patch
test "$(git hash-object ma2965/tmp/base.go)" = "$(cat ma2952/raw/engine.blob)"
for stage in ma2940 ma2941 ma2943 ma2948 ma2950 ma2951;do
 cp "$stage/compact_test.go" "ma2965/src/${stage}_test.go"
done
python3 ma2959/apply.py ma2965/tmp/base.go ma2965/tmp/prototype.go
python3 ma2962/clean.py ma2965/tmp/base.go ma2965/tmp/prototype.go ma2965/tmp/validated.go
python3 ma2963/clean.py ma2965/tmp/validated.go ma2965/tmp/unstamped.go
cp ma2962/owning_test.go ma2965/src/
python3 - ma2965/tmp/prototype.go ma2965/src/old_decoder_test.go <<'GO_TEST'
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func ma2959OriginalDecode("),s.index("// ---- store-level state",s.index("func ma2959OriginalDecode("))
prefix="""package main
import ("encoding/binary"; "fmt"; "hash/crc32")
"""
Path(sys.argv[2]).write_text(prefix+s[a:b].replace("ma2959OriginalDecode","ma2962OriginalDecode",1))
GO_TEST

gofmt -w ma2965/tmp/unstamped.go ma2965/src/{ma*,owning,old_decoder}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2965/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2965/raw/engine.blob ]] || [[ "$(git hash-object ma2965/src/zeros3.go)" != "$(cat ma2965/raw/engine.blob)" ]];then
 cp ma2965/tmp/unstamped.go ma2965/src/zeros3.go
 rm -f ma2965/raw/stamp.log.stamp.sha256
 (cd ma2965/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2965/src/zeros3.go >ma2965/raw/engine.blob
fi
python3 - "$owner" ma2965/tmp/unstamped.go ma2965/src/zeros3.go <<'PY' >ma2965/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2965/src/zeros3.go || [[ $? == 1 ]]) >ma2965/sealed-df91-authority-portfolio-with-regroup.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2965/sealed-df91-authority-portfolio-with-regroup.patch >ma2965/raw/reapply.log
cmp "$tmp/zeros3.go" ma2965/src/zeros3.go
cd ma2965/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go ma*_test.go owning_test.go old_decoder_test.go)"
core='TestMA2943NoRows|TestMA2950AuthorityReachability|TestMA2951BoundedLegacyReads|TestMA2948AbruptRegroup|TestMA2940NativeCopyRestore|TestMA2940DeltaCopyRestore|TestMA2941FullRepack|TestB9CrossProcess|TestDF82GraphConcurrentAuthority|TestB9OnlineMaintenance|TestRepack_DuplicatePackedLocations|TestDF45ProducerIdentity|TestDF91GroupedDefault|TestMA2962OwningDecoder|TestB8RecordShape|TestAuthorityDeltaLifecycleAndReclaim|TestAuthorityRepFormAcrossStructuralKinds'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=850s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=1050s
for log in ../raw/{focus,race}.log;do
 grep 'MA2943 exact lane=history signed=24' "$log"
 grep 'MA2943 exact lane=unrelated signed=36' "$log"
 grep 'MA2950 complete signed=120' "$log"
 grep 'MA2951 complete signed=48' "$log"
 grep 'MA2948 complete signed=96' "$log"
 grep 'MA2940 complete signed=44' "$log"
 grep 'MA2940 delta exact signed=24' "$log"
 grep 'MA2941 complete signed=72' "$log"
 grep 'MA2962 owning exact three widths' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
