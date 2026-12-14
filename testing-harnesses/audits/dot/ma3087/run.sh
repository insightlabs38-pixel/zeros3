#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3087/run.exit || exit 0
. ./run-tools/run_phase.sh
for n in 3067 3070 3083;do python3 recovery-pack-audit/resume-maintenance.py . | grep "^ma$n durable_reuse" >/dev/null;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3087/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
cp "$owner" "$tmp/base.go"
patch --batch --fuzz=0 "$tmp/base.go" <ma3067/sealed-df94-comprehensive-audit-release.patch
test "$(git hash-object "$tmp/base.go")" = ecad5f59d7f6004bdf3ebc2d5498d1c2959ec3b4
python3 ma3075/clean.py "$owner" "$tmp/capture.go"
gofmt -w "$tmp/capture.go"
python3 ma3083/clean.py "$owner" "$tmp/capture.go" "$tmp/fill.go"
gofmt -w "$tmp/fill.go"
python3 ma3087/compose.py "$owner" "$tmp/fill.go" "$tmp/namespace.go"
gofmt -w "$tmp/namespace.go"
python3 - "$tmp/base.go" ma3087/tmp/unstamped.go ma3087/src/zeros3.go <<'PYPROOF' >ma3087/raw/generated.json
import hashlib,json,re,sys
from pathlib import Path
base,unstamped,final=(Path(x).read_text() for x in sys.argv[1:])
def part(s,k):
    return s.split('// BEGIN '+k+'\n',1)[1].split('\n// END '+k,1)[0]
def body(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
a=lambda s:{l.split(chr(39))[1]:l.split(chr(34))[1] for l in part(s,"rgProducerSums").splitlines() if l.lstrip().startswith(chr(39))}
assert body(unstamped)==body(final)
old,new=a(base),a(final)
assert old==new
print(json.dumps({"only_generated_regions_changed_by_stamp":True,"changed_producer_closures_vs_ma3067":[],"engine_sha256":hashlib.sha256(final.encode()).hexdigest()},indent=2))
PYPROOF
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" "$tmp/namespace.go" || [[ $? == 1 ]]) >"$tmp/namespace.patch"
cp "$tmp/base.go" ma3087/tmp/unstamped.go
patch --batch --fuzz=0 ma3087/tmp/unstamped.go <"$tmp/namespace.patch"
cp ma3087/tmp/unstamped.go "$tmp/inverse.go"
patch -R --batch --fuzz=0 "$tmp/inverse.go" <"$tmp/namespace.patch"
cmp "$tmp/base.go" "$tmp/inverse.go"
printf 'Exact inverse of checked namespace delta to MA3067: %s\n' "$(git hash-object "$tmp/inverse.go")" >ma3087/raw/inverse.txt
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3087/src/;done
cp ma3075/capture_test.go ma3087/src/audit_capture_test.go
cp ma3083/share_test.go ma3087/src/audit_share_test.go
sed 's/\.resetFrom(from)/.resetFrom(from,false)/g' ma3070/reposition_test.go >ma3087/src/audit_seek_test.go
cp ma2998/clean_test.go ma3087/src/audit_archive_test.go
test ! -L ma3087/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3087/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3087/raw/engine.blob ]] || [[ "$(git hash-object ma3087/src/zeros3.go)" != "$(cat ma3087/raw/engine.blob)" ]];then
 cp ma3087/tmp/unstamped.go ma3087/src/zeros3.go
 rm -f ma3087/raw/stamp.log.stamp.sha256
 (cd ma3087/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3087/src/zeros3.go >ma3087/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3087/src/zeros3.go || [[ $? == 1 ]]) >ma3087/sealed-df94-portfolio-with-checked-list.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3087/sealed-df94-portfolio-with-checked-list.patch >ma3087/raw/reapply.log
cmp "$tmp/zeros3.go" ma3087/src/zeros3.go
cd ma3087/src
gofmt -w audit_{capture,share,seek,archive}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_{capture,share,seek,archive}_test.go);$GOMAXPROCS"
tests='^(TestMA3070IteratorReset|TestMA3075CapturedGeneration|TestMA3075PageWaitOutsideLock|TestMA3083CheckedFlight|TestMA3083BoundedPending|TestDF68ListObjectsV2.*|TestListObjectsV2_.*|TestMA2998OfficialArchive|TestDF45ProducerIdentity|TestDF94MatchLocalEquivalence|TestDF89DF90SnapshotBundleRestoreLifecycle)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -timeout=820s -count=1
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -timeout=970s -count=1
for p in focus race;do
 grep -q 'MA3083 exact checked page fills' "../raw/$p.log"
 grep -q 'MA3070 exact iterator seeks=1206' "../raw/$p.log"
 grep -q 'MA2998 official archive signed=36' "../raw/$p.log"
done
grep -h -E 'MA3083 exact checked page fills|MA3070 exact iterator seeks=1206|MA2998 official archive signed=36|^--- PASS: TestDF94MatchLocalEquivalence' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
