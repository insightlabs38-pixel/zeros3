#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2754/run.exit ]] || grep -q 'phase .* exited' ma2754/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2753/run.exit || exit 0
test "$(cat ma2746/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2753/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2753/src/;done
python3 ma2753/diagnostic.py "$owner" ma2753/src/zeros3.go
python3 ma2753/harness.py ma2746/src/history_scan_test.go ma2753/src/history_scan_test.go
python3 ma2753/harness.py ma2746/healthy_groups_test.go ma2753/src/healthy_groups_test.go
gofmt -w ma2753/src/{zeros3.go,history_scan_test.go,healthy_groups_test.go}
cp ma2744/record_group_append_test.go ma2753/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2753/src/{zeros3.go,history_scan_test.go,healthy_groups_test.go,record_group_append_test.go,zeros3_b9_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2753/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase healthy ../raw/healthy.log bash -c '
 set -euo pipefail
 for i in {0..5};do
  case "$i" in
   0) modes=(stock pointers ids);;
   1) modes=(pointers ids stock);;
   2) modes=(ids stock pointers);;
   3) modes=(ids pointers stock);;
   4) modes=(pointers stock ids);;
   5) modes=(stock ids pointers);;
  esac
  for arm in "${modes[@]}";do
   env MA2753_PAIR="$i" MA2753_MODE="$arm" MA2753_ARM="$arm" ../tmp/runner -test.v -test.run "^TestMA2753HealthyGroups$" -test.timeout=130s
  done
 done'
run_phase history ../raw/history.log bash -c '
 set -euo pipefail
 order=(0 1 3 2)
 arms=(stock pointers ids ids-guard)
 for kept in 10 62;do
  for k in {0..7};do
   for off in "${order[@]}";do
    if ((k<4));then i=$(((k+off)%4));else i=$(((k+3-off)%4));fi
    env MA2753_SURVIVE="$kept" MA2753_PAIR="$k" MA2753_MODE="${arms[i]}" MA2753_HEAP=0 ../tmp/runner -test.v -test.run "^TestMA2753GroupedHistoryScan$" -test.timeout=130s
   done
  done
 done'
printf '0\n' >../run.exit
