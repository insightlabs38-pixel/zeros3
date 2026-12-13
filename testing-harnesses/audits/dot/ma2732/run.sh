#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..240};do
  [[ ! -f ma2729/run.exit ]] || break
  if grep -Eq 'phase .* exited [1-9]|FAILED' ma2729/driver.log;then exit 1;fi
  sleep 10
done
test "$(cat ma2729/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2732/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2732/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma2667/stage/baseline.go";bundle="$r/ma2729/src/zeros3.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$bundle")" = "$(cat ma2729/raw/engine.blob)"
gofmt -w ma2732/maintenance_ensemble_test.go
for arm in owner pack;do
  if [[ "$arm" == owner ]];then f="$owner";else f="$bundle";fi
  for t in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2732/$arm/";done
  cp "$f" "ma2732/$arm/zeros3.go"
  cp ma2732/maintenance_ensemble_test.go "ma2732/$arm/"
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$f" ma2732/maintenance_ensemble_test.go);$GOMAXPROCS"
  (cd "ma2732/$arm";run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2732/tmp/{owner,pack}-runner >ma2732/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2732/raw/runner.sha256 ma2732/maintenance_ensemble_test.go ma2732/run.sh);$GOMAXPROCS"
run_phase paired ma2732/raw/paired.log bash -c '
 set -euo pipefail
 for lane in bounded consolidation raw-pricing;do
  for w in 1 4;do
   for i in {0..5};do
    if ((i%2==0));then arms=(owner pack);else arms=(pack owner);fi
    for arm in "${arms[@]}";do
     env MA2732_LANE="$lane" MA2732_ARM="$arm" MA2732_PAIR="$i" ZEROS3_MAINT_WORKERS="$w" "ma2732/tmp/$arm-runner" -test.v -test.run "^TestMA2732PackMaintenanceEnsemble$" -test.timeout=100s
    done
   done
  done
 done
 '
printf '0\n' >ma2732/run.exit
