#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1883/run.exit ] || exit 0
test "$(cat ma1879/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for arm in base candidate; do
 (
 cd "ma1879/$arm"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1879_test.go audit_fixture_test.go);$GOMAXPROCS"
 if [ ! -s "../../ma1883/tmp/$arm.test" ]; then rm -f "../../ma1883/raw/$arm-compile.log.$arm-compile.sha256"; fi
 run_phase "$arm-compile" "../../ma1883/raw/$arm-compile.log" go test -c -o "../../ma1883/tmp/$arm.test" zeros3.go ma1879_test.go audit_fixture_test.go
 )
done
key="$(go version);$(sha256sum ma1879/{base,candidate}/zeros3.go ma1879/{base,candidate}/ma1879_test.go ma1775/tmp/ssa.tar)"
for round in 0 1 2 3; do
 for i in 0 1; do
  if [ "$(((round+i)%2))" = 0 ]; then cfg=4P; procs=4; gc=72; else cfg=noGC; procs=2; gc=off; fi
  export AUDIT_INPUT_KEY="$key;$cfg;$procs;$gc"
  for j in 0 1; do
   if [ "$(((round+j)%2))" = 0 ]; then lane=raw; else lane=deflate; fi
   for step in 0 1; do
    if [ "$(((step+round)%2))" = 0 ]; then arm=base; else arm=candidate; fi
    label="$cfg-$lane-$round-$arm"
    run_phase "$label" "ma1883/raw/$label.log" env GOMAXPROCS="$procs" GOGC="$gc" LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1883/tmp" MA1879_LAYOUT="$lane" "ma1883/tmp/$arm.test" -test.short -test.v -test.run '^TestMA1879AbsoluteArrivalsWithReaders$' -test.timeout 120s
    test "$(grep -c 'MA1879 row' "ma1883/raw/$label.log")" = 1
   done
  done
 done
done
for f in ma1883/raw/{4P,noGC}-*.log;do printf '%s ' "${f##*/}";grep 'MA1879 row' "$f";done >ma1883/raw/native.log
printf '0\n' >ma1883/run.exit
