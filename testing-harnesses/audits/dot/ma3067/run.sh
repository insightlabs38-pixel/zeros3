#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3067/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3067/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
bash ma2967/upstream-overlay.sh
old="$r/ma2967/upstream/zeros3.go"
bash ma3044/upstream-overlay.sh
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma3067/src/;done
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2884/upstream/$f" "ma3067/src/$f"; fi
done <ma2884/upstream-root.git-blobs
test ! -L ma3067/src/zeros3.go
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma2967/upstream/$f" "ma3067/src/$f";fi
done <ma2967/upstream-root.git-blobs
while read -r h f; do
 if [[ "$f" != zeros3.go ]]; then ln -sfn "$r/ma3044/upstream/$f" "ma3067/src/$f";fi
done <ma3044/upstream-root.git-blobs
bash ma3067/compose.sh >ma3067/raw/compose.log
test "$(cat ma3055/run.exit)" = 0 || test -s ma3055/raw/bounded.json
if [[ -L ma3067/src/zeros3_df92_test.go ]];then unlink ma3067/src/zeros3_df92_test.go;fi
cp ma2967/upstream/zeros3_df92_test.go ma3067/src/zeros3_df92_test.go
patch --batch --fuzz=0 ma3067/src/zeros3_df92_test.go <ma3055/bounded-concurrent-inventory-test.patch >>ma3067/raw/compose.log
cp ma2998/clean_test.go ma3067/src/direct_archive_test.go
cp ma2948/compact_test.go ma3067/src/abrupt_test.go
cp ma3020/clean_test.go ma3067/src/cancel_test.go
cp ma3057/dict_test.go ma3067/src/reset_test.go
cp ma3060/exact_test.go ma3067/src/reach_test.go
cp ma3063/exact_test.go ma3067/src/fused_test.go
cp ma3064/exact_test.go ma3067/src/grams_test.go
cp ma3042/identity_test.go ma3067/src/identity_test.go
python3 ma3042/apply.py "$owner" ma3067/tmp/identity.go
python3 ma3058/apply.py "$owner" ma3067/tmp/fused.go
python3 ma3054/apply.py "$owner" ma3067/tmp/grams.go
gofmt -w ma3067/tmp/{identity,fused,grams}.go ma3067/src/identity_test.go
python3 ma3049/clean.py ma3067/tmp/identity.go ma3067/tmp/unneeded-identity.go ma3067/src/identity_test.go
python3 ma3063/clean.py "$owner" ma3067/tmp/fused.go ma3067/tmp/unneeded-fused.go ma3067/src/frame_reference_test.go
python3 ma3064/clean.py "$owner" ma3067/tmp/grams.go ma3067/tmp/unneeded-grams.go ma3067/src/gram_reference_test.go
gofmt -w ma3067/tmp/unstamped.go ma3067/src/{direct_archive,abrupt,cancel,reset,reach,fused,grams,identity,frame_reference,gram_reference}_test.go
export MA3058_ARCHIVES="$r/lr735/fixture"
sha256sum -c ma3058/raw/holdout.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3067/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3067/raw/engine.blob ]] || [[ "$(git hash-object ma3067/src/zeros3.go)" != "$(cat ma3067/raw/engine.blob)" ]];then
 cp ma3067/tmp/unstamped.go ma3067/src/zeros3.go
 rm -f ma3067/raw/stamp.log.stamp.sha256
 (cd ma3067/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3067/src/zeros3.go >ma3067/raw/engine.blob
fi
python3 - "$owner" ma3067/tmp/unstamped.go ma3067/src/zeros3.go <<'PY' >ma3067/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3067/src/zeros3.go || [[ $? == 1 ]]) >ma3067/sealed-df94-comprehensive-audit-release.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3067/sealed-df94-comprehensive-audit-release.patch >ma3067/raw/reapply.log
cmp "$tmp/zeros3.go" ma3067/src/zeros3.go
cd ma3067/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3_df92_test.go {direct_archive,abrupt,cancel,reset,reach,fused,grams,identity,frame_reference,gram_reference}_test.go)"
core='TestMA2998OfficialArchive|TestMA2948AbruptRegroup|TestMA3020FailedA|TestMA3049SameOpenFile|TestMA3049LegacyErrors|TestMA3057ExactResetStreams|TestMA3060Oracle|TestMA3063ExactStockFrames|TestMA3064ExactGramChoices|TestDF16NativePrimedLifecycle|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90DeltaCorruptPackedBaseReference|TestDF92LooseInventoryConcurrentPublish|TestDF92DF93Combined|TestDF94MatchLocalEquivalence|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=780s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=950s
for log in ../raw/{focus,race}.log;do
 grep 'MA2948 complete signed=96' "$log"
 grep 'MA2998 official archive signed=36' "$log"
 grep 'MA3020 exact A errors=12 canceled=12' "$log"
 grep 'MA3049 exact open inode and bounds=5' "$log"
 grep 'MA3057 exact seeded streams=25' "$log"
 grep 'MA3060 exact reach controls=3080' "$log"
 grep 'MA3063 exact stock frames and reconstruction=12' "$log"
 grep 'MA3064 exact gram profiles=5' "$log"
 grep '^--- PASS: TestDF16NativePrimedLifecycle' "$log"
 grep '^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle' "$log"
 grep '^--- PASS: TestDF92LooseInventoryConcurrentPublish' "$log"
 grep '^--- PASS: TestDF92DF93Combined' "$log"
 grep '^--- PASS: TestDF94MatchLocalEquivalence' "$log"
done >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
