#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2813/run.exit || exit 0
test "$(cat ma2806/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2813/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2813/src/;done
python3 ma2813/generate.py "$owner" ma2813/src/zeros3.go
sed -e 's/TestMA2808Publish/TestMA2813Publish/' -e 's/MA2808/MA2813/g' ma2808/publish_test.go >ma2813/src/publish_test.go
cp ma2777/archive_locator_test.go ma2813/src/
gofmt -w ma2813/src/{zeros3.go,publish_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2813/src/{zeros3.go,publish_test.go,archive_locator_test.go})"
(cd ma2813/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2813/tmp/runner ma2777/raw/archive-input.sha256 ma2813/run.sh)"
run_phase paired ma2813/raw/paired.log bash -c '
 set -euo pipefail
 arms=(stock expected)
 for v in 1 2;do
  for shape in short real-compressed dense;do
   case "$shape" in
    short) n=1024;;
    real-compressed) n=8192;;
    dense) n=65536;;
   esac
   for p in {0..5};do
    for off in 0 1;do
     a="${arms[$(((p+off)%2))]}"
     env ZEROS3_PACK_FORMAT="$v" MA2813_SHAPE="$shape" MA2813_VERSION="$v" MA2813_ROWS="$n" MA2813_MODE="$a" MA2813_PAIR="$p" ma2813/tmp/runner -test.v -test.run "^TestMA2813Publish$" -test.timeout=150s
    done
   done
  done
 done'
printf '0\n' >ma2813/run.exit
