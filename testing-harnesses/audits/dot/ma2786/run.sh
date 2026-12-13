#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2785/run.exit ]] || [[ -f ma2785/raw/paired.log.paired.sha256 ]];then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2786/run.exit || exit 0
test "$(cat ma2784/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2786/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture"
cp "$owner" ma2786/owner/zeros3.go
python3 ma2786/generate.py "$owner" ma2786/tmp/unstamped.go
gofmt -w ma2786/tmp/unstamped.go
cp ma2786/tmp/unstamped.go ma2786/primary/zeros3.go
python3 ma2786/harness.py ma2784/signed_pack_selection_test.go ma2786/tmp/native_signed_window_test.go
gofmt -w ma2786/tmp/native_signed_window_test.go
for arm in owner primary;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2786/$arm/";done
 cp ma2777/archive_locator_test.go ma2786/tmp/native_signed_window_test.go "ma2786/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2786/$arm/{zeros3.go,native_signed_window_test.go,archive_locator_test.go,zeros3_b9_test.go});$GOMAXPROCS"
 (cd "ma2786/$arm";run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2786/tmp/{owner,primary}-runner >ma2786/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2786/raw/runner.sha256 ma2784/raw/input-files.sha256 ma2777/raw/archive-input.sha256 ma2786/run.sh)"
run_phase traces ma2786/raw/traces.log bash -c '
 set -euo pipefail
 for lane in default windowed;do
  w=0;if [[ "$lane" == windowed ]];then w=1;fi
  for a in owner primary;do
   env ZEROS3_PACK_WINDOWS="$w" MA2786_TRACE=1 MA2784_MODE="$a" MA2784_LANE="$lane" MA2784_PAIR=trace "ma2786/tmp/$a-runner" -test.v -test.run "^TestMA2786SignedPackedWindow$" -test.timeout=170s
  done
 done'
run_phase paired ma2786/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2); arms=(owner placebo primary)
 for lane in default windowed;do
  w=0;if [[ "$lane" == windowed ]];then w=1;fi
  for k in {0..7};do
   for off in "${order[@]}";do
    if ((k%2==0));then i=$(((k+off)%3));else i=$(((k+3-off)%3));fi
    a="${arms[i]}"; binary="$a"; if [[ "$a" == placebo ]];then binary=owner;fi
    env ZEROS3_PACK_WINDOWS="$w" MA2784_MODE="$a" MA2784_LANE="$lane" MA2784_PAIR="$k" "ma2786/tmp/$binary-runner" -test.v -test.run "^TestMA2786SignedPackedWindow$" -test.timeout=170s
   done
  done
 done'
python3 ma2786/summarize.py ma2786/raw/paired.log >ma2786/raw/summary.json
if ! grep -q '"admitted": true' ma2786/raw/summary.json;then
 printf 'rejected\n' >ma2786/raw/decision.txt
 printf '0\n' >ma2786/run.exit
 exit 0
fi
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma2786/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma2786/raw/engine.blob ]] || [[ "$(git hash-object ma2786/primary/zeros3.go)" != "$(cat ma2786/raw/engine.blob)" ]];then
 cp ma2786/tmp/unstamped.go ma2786/primary/zeros3.go
 rm -f ma2786/raw/stamp.log.stamp.sha256
 (cd ma2786/primary;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma2786/primary/zeros3.go >ma2786/raw/engine.blob
fi
python3 - "$owner" ma2786/tmp/unstamped.go ma2786/primary/zeros3.go <<'PY' >ma2786/raw/generated.json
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
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2786/primary/zeros3.go || [[ $? == 1 ]]) >ma2786/sealed-primary-packed-window.patch
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2786/sealed-primary-packed-window.patch >ma2786/raw/reapply.log
cmp "$tmp/zeros3.go" ma2786/primary/zeros3.go
cd ma2786/primary
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum *.go);$(sha256sum ../raw/summary.json)"
core='TestMA2786SignedPackedWindow|TestTier_(LocatorPreferenceDifferential|LifecycleCompactMoveReads)|TestDF45ProducerIdentity'
run_phase focus ../raw/focus.log env ZEROS3_PACK_WINDOWS=1 MA2786_TRACE=1 MA2784_LANE=windowed MA2784_MODE=sealed MA2784_PAIR=sealed go test -short -v -run "^($core)$" -count=1 -timeout=260s
grep -q 'trace=true requests=96 bytes=334880' ../raw/focus.log
run_phase race ../raw/race.log env ZEROS3_PACK_WINDOWS=1 MA2786_TRACE=1 MA2784_LANE=windowed MA2784_MODE=sealed MA2784_PAIR=sealed go test -race -short -v -run "^($core)$" -count=1 -timeout=270s
grep -q 'trace=true requests=96 bytes=334880' ../raw/race.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
(file ../tmp/build-{amd64,arm64};sha256sum ../tmp/build-{amd64,arm64}) >../raw/build-artifacts.txt
printf 'sealed\n' >../raw/decision.txt
printf '0\n' >../run.exit
