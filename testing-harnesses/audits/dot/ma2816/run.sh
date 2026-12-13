#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2816/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2816/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2816/src/;done
python3 ma2816/generate.py "$owner" ma2816/src/zeros3.go
cp ma2808/publish_test.go ma2811/seal_test.go ma2777/archive_locator_test.go ma2816/src/
gofmt -w ma2816/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2816/src/{zeros3.go,publish_test.go,seal_test.go,archive_locator_test.go})"
(cd ma2816/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2816/tmp/runner ma2777/raw/archive-input.sha256 ma2816/run.sh)"
run_phase paired ma2816/raw/paired.log bash -c '
 set -euo pipefail
 for v in 1 2;do
  for shape in short dense real-compressed seal;do
   n=65536
   case "$shape" in short) n=1024;; real-compressed) n=8192;; esac
   for p in {0..5};do
    if ((p%2));then arms=(observed stock);else arms=(stock observed);fi
    for a in "${arms[@]}";do
     if [[ "$shape" == seal ]];then
      env MA2816_CRC="$a" MA2811_TAIL="$a" MA2811_PAIR="$p" MA2811_VERSION="$v" MA2811_RECORDS="$n" ma2816/tmp/runner -test.v -test.run "^TestMA2811Seal$" -test.timeout=140s
     else
      env MA2816_CRC="$a" ZEROS3_PACK_FORMAT="$v" MA2808_SHAPE="$shape" MA2808_VERSION="$v" MA2808_ROWS="$n" MA2808_MODE="$a" MA2808_PAIR="$p" ma2816/tmp/runner -test.v -test.run "^TestMA2808Publish$" -test.timeout=140s
     fi
    done
   done
  done
 done'
printf '0\n' >ma2816/run.exit
