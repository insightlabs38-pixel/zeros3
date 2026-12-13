#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2808/run.exit || exit 0
test "$(cat ma2806/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2808/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2808/owner/zeros3.go
python3 ma2806/generate.py "$owner" ma2808/tmp/diagnostic.go
python3 ma2808/clean.py ma2808/tmp/diagnostic.go ma2808/slab/zeros3.go
gofmt -w ma2808/slab/zeros3.go
for a in owner slab;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2808/$a/";done
 cp ma2808/publish_test.go ma2777/archive_locator_test.go "ma2808/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2808/"$a"/{zeros3.go,publish_test.go,archive_locator_test.go})"
 (cd "ma2808/$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2808/tmp/{owner,slab}-runner >ma2808/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2808/raw/runner.sha256 ma2777/raw/archive-input.sha256 ma2808/run.sh)"
run_phase paired ma2808/raw/paired.log bash -c '
 set -euo pipefail
 arms=(owner placebo slab)
 for v in 1 2;do
  for shape in short real-compressed dense;do
   case "$shape" in
    short) n=1024;;
    real-compressed) n=8192;;
    dense) n=65536;;
   esac
   for p in {0..5};do
    for off in 0 1 2;do
     if ((p%2));then i=$(((p+3-off)%3));else i=$(((p+off)%3));fi
     a="${arms[i]}";bin="$a";if [[ "$a" == placebo ]];then bin=owner;fi
     env ZEROS3_PACK_FORMAT="$v" MA2808_SHAPE="$shape" MA2808_VERSION="$v" MA2808_ROWS="$n" MA2808_MODE="$a" MA2808_PAIR="$p" ma2808/tmp/"$bin"-runner -test.v -test.run "^TestMA2808Publish$" -test.timeout=150s
    done
   done
  done
 done'
printf '0\n' >ma2808/run.exit
