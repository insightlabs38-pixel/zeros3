#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2817/run.exit || exit 0
test -s ma2808/publish_test.go
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2817/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2817/owner/zeros3.go
python3 ma2813/generate.py "$owner" ma2817/tmp/diagnostic.go
python3 ma2817/clean.py ma2817/tmp/diagnostic.go ma2817/expected/zeros3.go
sed -e 's/TestMA2808Publish/TestMA2817Publish/' -e 's/MA2808/MA2817/g' ma2808/publish_test.go >ma2817/tmp/publish_test.go
gofmt -w ma2817/expected/zeros3.go ma2817/tmp/publish_test.go
for a in owner expected;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2817/$a/";done
 cp ma2817/tmp/publish_test.go ma2777/archive_locator_test.go "ma2817/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2817/"$a"/{zeros3.go,publish_test.go,archive_locator_test.go})"
 (cd "ma2817/$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2817/tmp/{owner,expected}-runner >ma2817/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2817/raw/runner.sha256 ma2777/raw/archive-input.sha256 ma2817/run.sh)"
run_phase paired ma2817/raw/paired.log bash -c '
 set -euo pipefail
 arms=(owner placebo expected)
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
     env ZEROS3_PACK_FORMAT="$v" MA2817_SHAPE="$shape" MA2817_VERSION="$v" MA2817_ROWS="$n" MA2817_MODE="$a" MA2817_PAIR="$p" ma2817/tmp/"$bin"-runner -test.v -test.run "^TestMA2817Publish$" -test.timeout=150s
    done
   done
  done
 done'
printf '0\n' >ma2817/run.exit
