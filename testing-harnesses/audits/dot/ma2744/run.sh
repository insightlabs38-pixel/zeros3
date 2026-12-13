#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2743/run.exit ]] || grep -q 'phase .* exited' ma2743/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2744/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2744/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2744/src/;done
python3 ma2744/diagnostic.py "$owner" ma2744/src/zeros3.go
gofmt -w ma2744/{record_group_append_test.go,src/zeros3.go}
cp ma2744/record_group_append_test.go ma2744/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2744/src/{zeros3.go,record_group_append_test.go,zeros3_b9_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2744/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 3 2)
 arms=(stock presize reuse both)
 for shape in 0 1;do
  for k in {0..7};do
   for off in "${order[@]}";do
    if ((k<4));then i=$(((k+off)%4));else i=$(((k+3-off)%4));fi
    env MA2744_SHAPE="$shape" MA2744_PAIR="$k" MA2744_MODE="${arms[i]}" MA2744_ARM="${arms[i]}" ../tmp/runner -test.v -test.run "^TestMA2744NativeGroupedAppend$" -test.timeout=100s
   done
  done
 done
 '
printf '0\n' >../run.exit
