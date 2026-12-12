#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1872/run.exit ] || exit 0
test "$(cat ma1863/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
cp "$base/zeros3.go" ma1872/base/
cp ma1863/src/zeros3.go ma1872/candidate/
for arm in base candidate;do
 cp ma1872/ma1872_test.go "ma1872/$arm/"
 python3 run-tools/extract-signed-fixture.py "$base" "ma1872/$arm/audit_fixture_test.go"
 gofmt -w "ma1872/$arm/ma1872_test.go" "ma1872/$arm/audit_fixture_test.go"
 (
 cd "ma1872/$arm"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1872_test.go audit_fixture_test.go);$GOMAXPROCS"
 if [ ! -s "../tmp/$arm.test" ];then rm -f "../raw/$arm-compile.log.$arm-compile.sha256";fi
 run_phase "$arm-compile" "../raw/$arm-compile.log" go test -c -o "../tmp/$arm.test" zeros3.go ma1872_test.go audit_fixture_test.go
 )
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1872/{base,candidate}/zeros3.go ma1872/{base,candidate}/ma1872_test.go ma1775/tmp/ssa.tar);$GOMAXPROCS"
for round in 0 1 2 3 4 5;do
 for j in 0 1;do
  if [ "$(((j+round)%2))" = 0 ];then lane=raw;else lane=deflate;fi
  for step in 0 1;do
   if [ "$(((step+round)%2))" = 0 ];then arm=base;else arm=candidate;fi
   run_phase "probe-$lane-$round-$arm" "ma1872/raw/probe-$lane-$round-$arm.log" env LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1872/tmp" MA1872_LAYOUT="$lane" "ma1872/tmp/$arm.test" -test.short -test.v -test.run '^TestMA1872SustainedVerifyWithReaders$' -test.timeout 120s
   test "$(grep -c 'MA1872 row' "ma1872/raw/probe-$lane-$round-$arm.log")" = 1
  done
 done
done
cat ma1872/raw/probe-*.log >ma1872/raw/native.log
printf '0\n' >ma1872/run.exit
