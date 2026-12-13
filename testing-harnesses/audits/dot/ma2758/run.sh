#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..240};do
 if [[ -f ma2757/run.exit ]] || grep -q 'phase .* exited' ma2757/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2758/run.exit || exit 0
test "$(cat ma2754/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go";guard="$r/ma2754/src/zeros3.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$guard")" = "$(cat ma2754/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2758/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2758/portable_group_regression_test.go
for arm in owner guard;do
 f="$owner";if [[ "$arm" == guard ]];then f="$guard";fi
 for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2758/$arm/";done
 cp "$f" "ma2758/$arm/zeros3.go"
 cp ma2758/portable_group_regression_test.go "ma2758/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "ma2758/$arm/zeros3.go" ma2758/portable_group_regression_test.go "$base"/{zeros3_test.go,zeros3_b9_test.go});$GOMAXPROCS"
 if [[ "$arm" == owner ]];then
  (
   cd "ma2758/$arm"
   run_phase owner-negative ../raw/owner.log bash -c '
    set +e
    go test -short -v -run "^TestAuditFullAuthorityGroupIgnoresSealBytes$" -count=1 -timeout=120s >../tmp/owner-expected-failure.log 2>&1
    r=$?
    cat ../tmp/owner-expected-failure.log
    [[ "$r" == 1 ]] && grep -q "rewrote full groups containing only current records" ../tmp/owner-expected-failure.log
   '
  )
 else
  (
   cd "ma2758/$arm"
   run_phase guard-positive ../raw/guard.log go test -short -v -run '^TestAuditFullAuthorityGroupIgnoresSealBytes$' -count=1 -timeout=120s
  )
 fi
done
printf '0\n' >ma2758/run.exit
