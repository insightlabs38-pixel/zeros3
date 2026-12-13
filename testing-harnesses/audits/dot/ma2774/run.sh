#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2773/run.exit ]] || grep -q 'phase .* exited' ma2773/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2774/run.exit || exit 0
test "$(cat ma2768/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2774/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
cp "$owner" ma2774/owner/zeros3.go
python3 ma2768/generate.py "$owner" ma2774/p20/zeros3.go
gofmt -w ma2774/p20/zeros3.go
python3 ma2774/branchless.py ma2774/p20/zeros3.go ma2774/p24/zeros3.go
gofmt -w ma2774/p24/zeros3.go
for arm in owner p20 p24;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2774/$arm/";done
 python3 ma2774/harness.py ma2768/locator_boundary_test.go "$arm" "ma2774/$arm/locator_boundary_test.go"
 gofmt -w "ma2774/$arm/locator_boundary_test.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2774/$arm/{zeros3.go,locator_boundary_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
 (cd "ma2774/$arm"; run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
 if [[ "$arm" != owner ]];then
  run_phase "$arm-bounds" "ma2774/raw/$arm-bounds.log" "ma2774/tmp/$arm-runner" -test.v -test.run '^TestMA2774BoundaryRepresentation$' -test.timeout=70s
 fi
done
sha256sum ma2774/tmp/{owner,p20,p24}-runner >ma2774/raw/runner.sha256
for shape in modest large;do
 (cd "$r/ma2768/tmp/fixture-$shape";sha256sum -c "$r/ma2768/raw/input-$shape.sha256") >"ma2774/raw/before-$shape.log"
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2774/raw/runner.sha256 ma2768/raw/input-{modest,large}.sha256 ma2774/run.sh);$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
run_phase paired ma2774/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 3 2); arms=(owner placebo p20 p24)
 for shape in modest large;do
  if [[ "$shape" == modest ]];then n=262144;else n=524288;fi
  for k in {0..11};do
   for off in "${order[@]}";do
    a="${arms[$(((k+off)%4))]}"; binary="$a"; layout=compact
    if [[ "$a" == owner || "$a" == placebo ]];then binary=owner;layout=stock;fi
    env MA2768_RECORDS="$n" MA2768_FIXTURE="$PWD/ma2768/tmp/fixture-$shape" MA2768_SHAPE="$shape" MA2768_LAYOUT="$layout" MA2774_LABEL="$a" MA2768_PAIR="$k" "ma2774/tmp/$binary-runner" -test.v -test.run "^TestMA2774NativeLocatorProbes$" -test.timeout=170s
   done
  done
 done'
for shape in modest large;do
 (cd "$r/ma2768/tmp/fixture-$shape";sha256sum -c "$r/ma2768/raw/input-$shape.sha256") >"ma2774/raw/after-$shape.log"
 cmp "ma2774/raw/before-$shape.log" "ma2774/raw/after-$shape.log"
done
printf '0\n' >ma2774/run.exit
