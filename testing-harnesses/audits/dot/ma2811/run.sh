#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2811/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2811/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2811/src/;done
python3 ma2811/generate.py "$owner" ma2811/src/zeros3.go
cp ma2811/seal_test.go ma2777/archive_locator_test.go ma2811/src/
gofmt -w ma2811/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2811/src/{zeros3.go,archive_locator_test.go,seal_test.go})"
(cd ma2811/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2811/tmp/runner ma2777/raw/archive-input.sha256 ma2811/run.sh)"
run_phase paired ma2811/raw/paired.log bash -c '
 set -euo pipefail
 modes=(stock reserve slab)
 for v in 1 2;do
  for n in 16 4096 65536;do
   for p in {0..5};do
    for off in 0 1 2;do
     if ((p%2));then j=$(((p+3-off)%3));else j=$(((p+off)%3));fi
     a="${modes[j]}"
     env MA2811_TAIL="$a" MA2811_RECORDS="$n" MA2811_VERSION="$v" MA2811_PAIR="$p" ma2811/tmp/runner -test.v -test.run "^TestMA2811Seal$" -test.timeout=150s
    done
   done
  done
 done'
printf '0\n' >ma2811/run.exit
