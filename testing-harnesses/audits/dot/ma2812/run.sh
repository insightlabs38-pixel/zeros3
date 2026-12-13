#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2812/run.exit || exit 0
test "$(cat ma2807/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2812/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2809_FIXTURE="$r/ma2777/tmp/archive-fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2809/raw/runner.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2812/src/;done
python3 ma2812/generate.py "$owner" ma2812/src/zeros3.go
cp ma2809/publish_test.go ma2777/archive_locator_test.go ma2812/src/
gofmt -w ma2812/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2812/src/{zeros3.go,publish_test.go,archive_locator_test.go})"
(cd ma2812/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2812/tmp/runner ma2809/raw/runner.sha256 ma2777/raw/{archive-input.sha256,input-archive-store.sha256} ma2812/run.sh)"
run_phase paired ma2812/raw/paired.log bash -c '
 set -euo pipefail
 arms=(owner placebo broad scoped); order=(0 1 3 2)
 for hit in 0 30 100;do
  for p in {0..5};do
   full=0;if ((p==0));then full=1;fi
   for off in "${order[@]}";do
    i=$(((p+off)%4))
    a="${arms[i]}"
   case "$a" in
     scoped) bin=ma2812/tmp/runner;;
     broad)bin=ma2809/tmp/batch-runner;;
     *)bin=ma2809/tmp/owner-runner;;
   esac
    env MA2809_FULL="$full" MA2809_HIT="$hit" MA2809_MODE="$a" MA2809_PAIR="$p" "$bin" -test.v -test.run "^TestMA2809Publish$" -test.timeout=145s
   done
  done
 done'
(cd "$MA2809_FIXTURE";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2812/raw/unchanged.log
printf '0\n' >ma2812/run.exit
