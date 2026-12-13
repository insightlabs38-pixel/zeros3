#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 [[ ! -f ma2788/tmp/wide-fixture/.ma2788-ready ]] || break
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2791/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2791/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture"
test -f "$MA2784_FIXTURE/.ma2784-ready"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2791/src/;done
python3 ma2791/generate.py "$owner" ma2791/src/zeros3.go
python3 ma2791/harness.py ma2784/signed_pack_selection_test.go ma2791/src/tiny_test.go ma2788/wide_test.go ma2791/src/wide_test.go
cp ma2777/archive_locator_test.go ma2791/src/
gofmt -w ma2791/src/{zeros3.go,tiny_test.go,wide_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2791/src/{zeros3.go,archive_locator_test.go,tiny_test.go,wide_test.go})"
(cd ma2791/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2791/tmp/runner ma2784/raw/input-files.sha256 ma2777/raw/archive-input.sha256)"
if [[ -f "$MA2788_FIXTURE/.ma2788-ready" ]];then
 export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2788/raw/input-wide.sha256)"
 export MA2791_SHAPES="Tiny Wide"
else
 export MA2791_SHAPES="Tiny"
fi
run_phase counts ma2791/raw/counts.log bash -c '
 set -euo pipefail
 for type in $MA2791_SHAPES;do
  for a in stock tiny-inline off;do
   env ZEROS3_CHUNK_CACHE_MIB=0 MA2791_PREFETCH="$a" MA2791_TRACE=1 MA2791_PAIR=count "ma2791/tmp/runner" -test.v -test.run "^TestMA2791${type}$" -test.timeout=100s
  done
 done'
run_phase paired ma2791/raw/paired.log bash -c '
 set -euo pipefail
 modes=(stock tiny-inline off)
 for type in $MA2791_SHAPES;do
  for n in 0 32;do
   for p in {0..5};do
    for off in 0 1 2;do
     if ((p%2));then k=$(((p+3-off)%3));else k=$(((p+off)%3));fi
     a="${modes[k]}"
     env ZEROS3_CHUNK_CACHE_MIB="$n" MA2791_PREFETCH="$a" MA2791_PAIR="$p" "ma2791/tmp/runner" -test.v -test.run "^TestMA2791${type}$" -test.timeout=100s
    done
   done
  done
 done'
printf '0\n' >ma2791/run.exit
