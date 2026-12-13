#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..450};do
 [[ ! -f ma2798/run.exit ]] || break
 sleep 8
done
test "$(cat ma2798/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2800/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2800/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture" MA2793_RELEASE="$r/ma2755/tmp/fixture-release"
owner="$r/ma2667/stage/baseline.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
sha256sum -c ma2798/raw/runner.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2800/src/;done
cp ma2798/tmp/{tiny,wide}_test.go ma2798/{natural,concurrent}_test.go ma2777/archive_locator_test.go ma2755/object_maintenance_test.go ma2800/remote_guard_test.go ma2800/src/
python3 ma2800/generate.py "$owner" ma2800/tmp/unstamped.go
gofmt -w ma2800/{tmp/unstamped.go,src/remote_guard_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2800/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2800/raw/engine.blob ]] || [[ "$(git hash-object ma2800/src/zeros3.go)" != "$(cat ma2800/raw/engine.blob)" ]];then
 cp ma2800/tmp/unstamped.go ma2800/src/zeros3.go
 rm -f ma2800/raw/stamp.log.stamp.sha256
 (cd ma2800/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2800/src/zeros3.go >ma2800/raw/engine.blob
fi
python3 - "$owner" ma2800/tmp/unstamped.go ma2800/src/zeros3.go <<'PY' >ma2800/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2800/src/zeros3.go || [[ $? == 1 ]]) >ma2800/sealed-local-small-piece-prefetch.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2800/sealed-local-small-piece-prefetch.patch >ma2800/raw/reapply.log
cmp "$tmp/zeros3.go" ma2800/src/zeros3.go
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2800/src/{zeros3.go,tiny_test.go,wide_test.go,natural_test.go,concurrent_test.go,remote_guard_test.go} ma2784/raw/input-files.sha256 ma2788/raw/input-wide.sha256 ma2793/raw/input.sha256 ma2798/raw/runner.sha256)"
(cd ma2800/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
run_phase guard ma2800/raw/guard.log env ZEROS3_CHUNK_CACHE_MIB=0 ma2800/tmp/runner -test.v -test.run '^TestMA2800RemoteGuard$' -test.timeout=95s
grep -q 'local demand and registered-remote prefetch' ma2800/raw/guard.log
run_phase paired ma2800/raw/paired.log bash -c '
 set -euo pipefail
 modes=(owner placebo old-skip guarded);order=(0 1 3 2)
 for n in 0 32;do
  for p in {0..5};do
   for off in "${order[@]}";do
    a="${modes[$(((p+off)%4))]}"
    case "$a" in
     guarded)bin=ma2800/tmp/runner;;
     old-skip)bin=ma2798/tmp/tiny-runner;;
     *)bin=ma2798/tmp/owner-runner;;
    esac
    env ZEROS3_CHUNK_CACHE_MIB="$n" MA2798_MODE="$a" MA2798_PAIR="$p" "$bin" -test.v -test.run "^TestMA2798Tiny$" -test.timeout=125s
   done
  done
 done'
cd ma2800/src
run_phase focus ../raw/focus.log env ZEROS3_CHUNK_CACHE_MIB=32 MA2798_MODE=guarded MA2798_PAIR=sealed go test -short -v -run '^Test(MA2798(Natural|Wide)|DF45ProducerIdentity|DF22RemoteOffloadReadRecallCollect)$' -count=1 -timeout=260s
run_phase race ../raw/race.log env ZEROS3_CHUNK_CACHE_MIB=32 MA2798_MODE=guarded MA2798_PAIR=sealed go test -race -short -v -run '^Test(MA2800RemoteGuard|MA2798Concurrent|B5RepeatedSpanAdmitsAuthority)$' -count=1 -timeout=300s
grep -q 'local demand and registered-remote prefetch' ../raw/race.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf '0\n' >../run.exit
