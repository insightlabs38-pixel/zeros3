#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
if [[ ! -x ma3279/tmp/stock.test || ! -x ma3279/tmp/flat.test || ! -s ma3279/tmp/fixture/cases.json ]]; then
 bash ma3279/run.sh --materials
fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3289/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3279/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOMAXPROCS=2 GOCACHE="$d/cache"
export MA3279_ROOT="$r/ma3279/tmp/fixture"
test -s "$MA3279_ROOT/cases.json"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3279/tmp/{stock,flat}.test "$MA3279_ROOT/cases.json");$GOMAXPROCS"
for arm in stock flat; do
  profile="$r/ma3289/raw/$arm.pprof"
  if [[ ! -s "$profile" ]];then rm -f "ma3289/raw/$arm-profile.log.$arm-profile.sha256";fi
  run_phase "$arm-profile" "ma3289/raw/$arm-profile.log" env MA3279_ROUND=0 MA3279_ARM=1 \
    "$r/ma3279/tmp/$arm.test" -test.v -test.run '^TestMA3279AppliedProofPhase$' -test.memprofile="$profile" -test.memprofilerate=64 -test.timeout=180s
  test "$(grep -c 'MA3279 exact' "ma3289/raw/$arm-profile.log")" = 2
  go tool pprof -focus=verifyBodiesDeep -top -alloc_space -nodecount=24 "$r/ma3279/tmp/$arm.test" "$profile" >"ma3289/raw/$arm-top-bytes.txt"
  go tool pprof -focus=verifyBodiesDeep -top -alloc_objects -nodecount=24 "$r/ma3279/tmp/$arm.test" "$profile" >"ma3289/raw/$arm-top-counts.txt"
done
printf '0\n' >ma3289/run.exit
