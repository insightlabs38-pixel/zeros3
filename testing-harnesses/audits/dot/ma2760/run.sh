#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..150};do
 if [[ -f ma2759/run.exit ]] || grep -q 'phase .* exited' ma2759/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2760/run.exit || exit 0
test "$(cat ma2746/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2754/src/zeros3.go"
test "$(git hash-object "$owner")" = "$(cat ma2754/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2760/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2760/src/;done
python3 ma2760/diagnostic.py "$owner" ma2760/src/zeros3.go
python3 ma2760/harness.py ma2746/src/history_scan_test.go ma2760/src/history_scan_test.go
python3 ma2760/harness.py ma2746/healthy_groups_test.go ma2760/src/healthy_groups_test.go
gofmt -w ma2760/src/{zeros3.go,history_scan_test.go,healthy_groups_test.go}
cp ma2744/record_group_append_test.go ma2760/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2760/src/{zeros3.go,history_scan_test.go,healthy_groups_test.go,record_group_append_test.go,zeros3_b9_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2760/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase healthy ../raw/healthy.log bash -c '
 set -euo pipefail
 for i in {0..5};do
  if ((i%2==0));then modes=(stock fast);else modes=(fast stock);fi
  for arm in "${modes[@]}";do
   env MA2760_PAIR="$i" MA2760_MODE="$arm" MA2760_ARM="$arm" ../tmp/runner -test.v -test.run "^TestMA2760HealthyGroups$" -test.timeout=130s
  done
 done'
run_phase history ../raw/history.log bash -c '
 set -euo pipefail
 for kept in 10 62;do
  for i in {0..5};do
   if ((i%2==0));then arms=(stock fast);else arms=(fast stock);fi
   for arm in "${arms[@]}";do
    env MA2760_SURVIVE="$kept" MA2760_PAIR="$i" MA2760_MODE="$arm" MA2760_HEAP=0 ../tmp/runner -test.v -test.run "^TestMA2760GroupedHistoryScan$" -test.timeout=130s
   done
  done
 done'
printf '0\n' >../run.exit
