#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2799/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2799/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2799/src/;done
python3 ma2799/generate.py "$owner" ma2799/src/zeros3.go
python3 ma2777/harness.py ma2768/locator_boundary_test.go owner ma2799/tmp/owner-probe.go
sed -e 's/TestMA2777NativeLocatorProbes/TestMA2799NativeProbes/' -e 's/MA2777 shape=/MA2799 shape=/' ma2799/tmp/owner-probe.go >ma2799/src/span_test.go
cp ma2799/points_test.go ma2799/src/
cp ma2777/archive_locator_test.go ma2799/src/
gofmt -w ma2799/src/{zeros3.go,span_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2799/src/{zeros3.go,archive_locator_test.go,span_test.go,points_test.go})"
(cd ma2799/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2799/tmp/runner ma2777/raw/{archive-input.sha256,input-archive-store.sha256} ma2768/raw/input-large.sha256)"
run_phase points ma2799/raw/points.log bash -c '
 set -euo pipefail
 for a in stock stack;do
  env MA2799_SCRATCH="$a" MA2768_FIXTURE="$PWD/ma2777/tmp/archive-fixture" ma2799/tmp/runner -test.v -test.run "^TestMA2799Rows$" -test.timeout=120s
 done'
run_phase paired ma2799/raw/paired.log bash -c '
 set -euo pipefail
 for shape in large archive;do
  src=""; n=524288; dir="$PWD/ma2768/tmp/fixture-large"
  if [[ "$shape" == archive ]];then src="$MA2777_ARCHIVES";n=131072;dir="$PWD/ma2777/tmp/archive-fixture";fi
  for p in {0..5};do
   if ((p%2));then order=(stack stock);else order=(stock stack);fi
   for a in "${order[@]}";do
    env MA2799_SCRATCH="$a" MA2768_RECORDS="$n" MA2768_FIXTURE="$dir" MA2777_SAMPLE_ARCHIVES="$src" MA2768_SHAPE="$shape" MA2777_LABEL="$a" MA2768_PAIR="$p" ma2799/tmp/runner -test.v -test.run "^TestMA2799NativeProbes$" -test.timeout=180s
   done
  done
 done'
(cd ma2768/tmp/fixture-large;sha256sum -c "$r/ma2768/raw/input-large.sha256") >ma2799/raw/unchanged-large.log
(cd ma2777/tmp/archive-fixture;sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2799/raw/unchanged-archive.log
printf '0\n' >ma2799/run.exit
