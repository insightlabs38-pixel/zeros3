#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2744/run.exit ]] || grep -q 'phase .* exited' ma2744/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2745/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2745/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2745/src/;done
python3 ma2745/diagnostic.py "$owner" ma2745/src/zeros3.go
gofmt -w ma2745/{rewrite_memory_test.go,src/zeros3.go}
cp ma2745/rewrite_memory_test.go ma2744/record_group_append_test.go ma2745/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2745/src/{zeros3.go,rewrite_memory_test.go,record_group_append_test.go,zeros3_b9_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2745/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase matrix ../raw/matrix.log bash -c '
 set -euo pipefail
 for kept in 10 62;do
  for i in {0..5};do
   if ((i%2==0));then arms=(stock compact);else arms=(compact stock);fi
   for arm in "${arms[@]}";do
    env MA2745_SURVIVE="$kept" MA2745_PAIR="$i" MA2745_MODE="$arm" MA2745_HEAP=0 ../tmp/runner -test.v -test.run "^TestMA2745GroupedCarryMemory$" -test.timeout=130s
   done
  done
  for arm in stock compact;do
   env MA2745_SURVIVE="$kept" MA2745_PAIR=heap MA2745_MODE="$arm" MA2745_HEAP=1 ../tmp/runner -test.v -test.run "^TestMA2745GroupedCarryMemory$" -test.timeout=130s
  done
 done
 '
printf '0\n' >../run.exit
