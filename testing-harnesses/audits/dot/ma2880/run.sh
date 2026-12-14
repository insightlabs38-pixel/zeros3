#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2880/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2880/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
sha256sum -c ma2777/raw/archive-input.sha256
owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2880/src/;done
cp "$owner" ma2880/tmp/fenced.go
patch --batch --fuzz=0 ma2880/tmp/fenced.go <ma2864/sealed-dense-locator-fence.patch
test "$(git hash-object ma2880/tmp/fenced.go)" = "$(cat ma2864/raw/engine.blob)"
python3 ma2880/clean.py ma2880/tmp/fenced.go ma2880/tmp/unstamped.go
cp ma2880/reopen_test.go ma2864/split_test.go ma2777/archive_locator_test.go ma2880/src/
gofmt -w ma2880/tmp/unstamped.go ma2880/src/{reopen,split}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2880/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2880/raw/engine.blob ]] || [[ "$(git hash-object ma2880/src/zeros3.go)" != "$(cat ma2880/raw/engine.blob)" ]];then
 cp ma2880/tmp/unstamped.go ma2880/src/zeros3.go
 rm -f ma2880/raw/stamp.log.stamp.sha256
 (cd ma2880/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2880/src/zeros3.go >ma2880/raw/engine.blob
fi
python3 - "$owner" ma2880/tmp/unstamped.go ma2880/src/zeros3.go <<'PY' >ma2880/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2880/src/zeros3.go || [[ $? == 1 ]]) >ma2880/sealed-dense-locator-with-buffered-open.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2880/sealed-dense-locator-with-buffered-open.patch >ma2880/raw/reapply.log
cmp "$tmp/zeros3.go" ma2880/src/zeros3.go
(diff -u --label a/zeros3.go --label b/zeros3.go ma2880/tmp/fenced.go ma2880/src/zeros3.go || [[ $? == 1 ]]) >ma2880/sealed-incremental-buffered-open.patch
cp ma2880/tmp/fenced.go "$tmp/increment.go"
patch --batch --fuzz=0 "$tmp/increment.go" <ma2880/sealed-incremental-buffered-open.patch >ma2880/raw/increment.log
cmp "$tmp/increment.go" ma2880/src/zeros3.go

cd ma2880/src
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go reopen_test.go split_test.go archive_locator_test.go)"
core='TestMA2880AppliedReopen|TestMA2864NativeSplitRunBinding|TestMA2864FenceScope|TestDF21LocatorRunsDifferential|TestDF21LocatorRunsStalePack|TestDF21LocatorRunsLifecycle|TestLocator_ReloadNeverExposesPartialIndex|TestDF63LocatorRunTruncatedUnderMapping|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log go test -short -v -run "^($core)$" -count=1 -timeout=260s
run_phase race ../raw/race.log go test -race -short -v -run "^($core)$" -count=1 -timeout=400s
python3 - "$r/ma2869/raw/byte-proof.txt" ../raw/{focus,race}.log <<'PY2' >../raw/byte-proof.txt
import re,sys
from pathlib import Path
expect=re.search(r'exact-pack-tree=([a-f0-9]{64})',Path(sys.argv[1]).read_text())[1]
for name in sys.argv[2:]:
 line=next(l for l in Path(name).read_text().splitlines() if 'MA2880 complete signed=' in l)
 assert f'signed=24 exact-pack-tree={expect}' in line,(name,line)
 print(f"{name}: {expect} / 24 signed ranges")
PY2
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
