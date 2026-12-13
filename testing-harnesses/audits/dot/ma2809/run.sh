#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2809/run.exit || exit 0
test "$(cat ma2807/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2809/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2809_FIXTURE="$r/ma2777/tmp/archive-fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2809/owner/zeros3.go
python3 ma2807/generate.py "$owner" ma2809/tmp/diagnostic.go
python3 ma2809/clean.py ma2809/tmp/diagnostic.go ma2809/batch/zeros3.go
gofmt -w ma2809/batch/zeros3.go
for a in owner batch;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2809/$a/";done
 cp ma2809/publish_test.go ma2777/archive_locator_test.go "ma2809/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2809/"$a"/{zeros3.go,publish_test.go,archive_locator_test.go})"
 (cd "ma2809/$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2809/tmp/{owner,batch}-runner >ma2809/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2809/raw/runner.sha256 ma2777/raw/{archive-input.sha256,input-archive-store.sha256} ma2809/run.sh)"
run_phase paired ma2809/raw/paired.log bash -c '
 set -euo pipefail
 arms=(owner placebo batch)
 for hit in 0 30 100;do
  for p in {0..5};do
   full=0;if ((p==0));then full=1;fi
   for off in 0 1 2;do
    if ((p%2));then i=$(((p+3-off)%3));else i=$(((p+off)%3));fi
    a="${arms[i]}";bin="$a";if [[ "$a" == placebo ]];then bin=owner;fi
    env MA2809_FULL="$full" MA2809_HIT="$hit" MA2809_MODE="$a" MA2809_PAIR="$p" ma2809/tmp/"$bin"-runner -test.v -test.run "^TestMA2809Publish$" -test.timeout=145s
   done
  done
 done'
(cd "$MA2809_FIXTURE";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2809/raw/unchanged.log
printf '0\n' >ma2809/run.exit
