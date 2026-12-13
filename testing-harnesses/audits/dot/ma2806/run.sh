#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2806/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2806/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2806/src/;done
python3 ma2806/generate.py "$owner" ma2806/src/zeros3.go
cp ma2806/finish_test.go ma2777/archive_locator_test.go ma2806/src/
gofmt -w ma2806/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2806/src/{zeros3.go,archive_locator_test.go,finish_test.go})"
(cd ma2806/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2806/tmp/runner ma2777/raw/archive-input.sha256 ma2806/run.sh)"
run_phase paired ma2806/raw/paired.log bash -c '
 set -euo pipefail
 for v in 1 2; do
  for shape in short edge crossing dense mixed;do
   case "$shape" in
    short) n=8;;
    edge) n=1024;;
    crossing) n=1025;;
    dense) n=65536;;
    mixed) n=4096;;
   esac
   for p in {0..5};do
    if ((p%2));then arms=(slab stock);else arms=(stock slab);fi
    for a in "${arms[@]}";do
     env ZEROS3_PACK_FORMAT="$v" MA2806_SHAPE="$shape" MA2806_ROWS="$n" MA2806_VERSION="$v" MA2806_FINISH="$a" MA2806_PAIR="$p" ma2806/tmp/runner -test.v -test.run "^TestMA2806Finish$" -test.timeout=110s
    done
   done
  done
 done'
printf '0\n' >ma2806/run.exit
