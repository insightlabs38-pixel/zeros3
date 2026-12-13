#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2782/run.exit ]] || grep -q 'phase .* exited' ma2782/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2783/run.exit || exit 0
test "$(cat ma2777/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2783/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2783/src/;done
python3 ma2783/generate.py "$owner" ma2783/src/zeros3.go
gofmt -w ma2783/src/zeros3.go
cp ma2783/lazy_read_test.go ma2777/archive_locator_test.go ma2783/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2783/src/{zeros3.go,lazy_read_test.go,archive_locator_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
(cd ma2783/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
sha256sum ma2783/tmp/runner >ma2783/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2783/raw/runner.sha256 ma2768/raw/input-large.sha256 ma2777/raw/input-archive-store.sha256 ma2783/run.sh)"
run_phase order ma2783/raw/order.log env MA2783_MODE=lazy ma2783/tmp/runner -test.v -test.run '^TestMA2783TierOrder$' -test.timeout=90s
run_phase counts ma2783/raw/counts.log bash -c '
 set -euo pipefail
 for arm in stock lazy;do
  env MA2783_MODE="$arm" MA2783_COUNT=1 MA2783_SHAPE=large MA2783_RECORDS=524288 MA2783_PAIR=count MA2783_FIXTURE="$PWD/ma2768/tmp/fixture-large" ma2783/tmp/runner -test.v -test.run "^TestMA2783ReadPackBytes$" -test.timeout=160s
 done'
run_phase paired ma2783/raw/paired.log bash -c '
 set -euo pipefail
 for shape in large archive;do
  src=""
  if [[ "$shape" == archive ]];then
   n=131072; store="$PWD/ma2777/tmp/archive-fixture"; src="$MA2777_ARCHIVES"
  else
   n=524288; store="$PWD/ma2768/tmp/fixture-large"
  fi
  for k in {0..5};do
   if ((k%2==0));then arms=(stock lazy);else arms=(lazy stock);fi
   for a in "${arms[@]}";do
    env MA2783_MODE="$a" MA2783_SHAPE="$shape" MA2783_RECORDS="$n" MA2783_PAIR="$k" MA2783_FIXTURE="$store" MA2777_SAMPLE_ARCHIVES="$src" ma2783/tmp/runner -test.v -test.run "^TestMA2783ReadPackBytes$" -test.timeout=200s
   done
  done
 done'
printf '0\n' >ma2783/run.exit
