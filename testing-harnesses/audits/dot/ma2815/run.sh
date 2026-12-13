#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2815/run.exit || exit 0
test -s ma2807/generate.py
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2815/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2815_FIXTURE="$r/ma2777/tmp/archive-fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2815/owner/zeros3.go
python3 ma2807/generate.py "$owner" ma2815/tmp/diagnostic.go
python3 ma2809/clean.py ma2815/tmp/diagnostic.go ma2815/broad/zeros3.go
python3 ma2812/generate.py "$owner" ma2815/scoped/zeros3.go
gofmt -w ma2815/{broad,scoped}/zeros3.go
for a in owner broad scoped;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2815/$a/";done
 cp ma2815/publish_test.go ma2777/archive_locator_test.go "ma2815/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2815/"$a"/{zeros3.go,publish_test.go,archive_locator_test.go})"
 (cd "ma2815/$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2815/tmp/{owner,broad,scoped}-runner >ma2815/raw/runner.sha256
if [[ ! -f "$MA2815_FIXTURE/.ma2777-ready" ]]; then
 mkdir -p "$MA2815_FIXTURE"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2815/raw/runner.sha256 ma2777/raw/archive-input.sha256)"
 run_phase seed ma2815/raw/seed.log env MA2777_BUILD="$MA2815_FIXTURE" ma2815/tmp/owner-runner -test.v -test.run '^TestMA2777BuildArchivePacks$' -test.timeout=200s
 grep -q 'entries=131072' ma2815/raw/seed.log
 (cd "$MA2815_FIXTURE";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2815/raw/restored.log
 touch "$MA2815_FIXTURE/.ma2777-ready"
fi

export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2815/raw/runner.sha256 ma2777/raw/{archive-input.sha256,input-archive-store.sha256} ma2815/run.sh)"
run_phase paired ma2815/raw/paired.log bash -c '
 set -euo pipefail
 arms=(owner placebo broad scoped);order=(0 1 3 2)
 for hit in 0 30 100;do
  for p in {0..5};do
   full=0;if ((p==0));then full=1;fi
   for off in "${order[@]}";do
    i=$(((p+off)%4))
    a="${arms[i]}";bin="$a";if [[ "$a" == placebo ]];then bin=owner;fi
    env MA2815_ROWS=65536 MA2815_FULL="$full" MA2815_HIT="$hit" MA2815_MODE="$a" MA2815_PAIR="$p" ma2815/tmp/"$bin"-runner -test.v -test.run "^TestMA2815Publish$" -test.timeout=145s
   done
  done
 done'
(cd "$MA2815_FIXTURE";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2815/raw/unchanged.log
printf '0\n' >ma2815/run.exit
