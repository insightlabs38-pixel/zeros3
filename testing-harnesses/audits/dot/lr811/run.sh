#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2746/run.exit ]] || grep -q 'phase .* exited' ma2746/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr811/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr811/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" lr811/src/;done
python3 lr811/diagnostic.py "$owner" lr811/src/zeros3.go
gofmt -w lr811/{group_membership_test.go,src/zeros3.go}
cp lr811/group_membership_test.go ma2744/record_group_append_test.go lr811/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr811/src/{zeros3.go,group_membership_test.go,record_group_append_test.go,zeros3_b9_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd lr811/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for shape in burst stripe wave;do
  for i in {0..5};do
   if ((i%2==0));then modes=(stock coalesce);else modes=(coalesce stock);fi
   for mode in "${modes[@]}";do
    env LR811_SHAPE="$shape" LR811_MODE="$mode" LR811_PAIR="$i" ../tmp/runner -test.v -test.run "^TestLR811MembershipNative$" -test.timeout=130s
   done
  done
 done
 '
printf '0\n' >../run.exit
