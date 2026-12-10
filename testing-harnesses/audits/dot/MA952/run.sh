#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma952/run.exit ] && [ "$(cat ma952/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma952/run.exit.tmp;mv ma952/run.exit.tmp ma952/run.exit' EXIT
test "$(cat ma939/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
test "$(cat ma948/qualify.exit)" = 0
if [ ! -f ma952/fixtures.exit ];then
 python ma952/fixtures.py >ma952/raw/fixtures.log 2>&1
 echo 0 >ma952/fixtures.exit.tmp
 mv ma952/fixtures.exit.tmp ma952/fixtures.exit
fi
sha256sum ma952/data/*.pack >ma952/raw/fixture-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma952/tmp"
for arm in base candidate;do
 if [ -s "ma952/raw/$arm.bin-sha" ] && sha256sum -c "ma952/raw/$arm.bin-sha" >/dev/null 2>&1;then continue;fi
 cp ma879/pristine/{go.mod,*_test.go} ma952/"$arm"/
 cp ma952/ma952_test.go ma952/"$arm"/
 if [ "$arm" = base ];then cp ma939/source/zeros3.go ma952/"$arm"/;else
  cp ma939/source/zeros3.go ma952/"$arm"/
  python ma952/strip-stamp.py
  patch --batch --fuzz=0 -s -d ma952/"$arm" -p1 <ma952/raw/ma948-without-stamp.patch
 fi
 (cd ma952/"$arm";go test -c -o "../$arm.test")>"ma952/raw/$arm.build.log" 2>&1
 sha256sum "ma952/$arm.test" >"ma952/raw/$arm.bin-sha.pending"
 mv "ma952/raw/$arm.bin-sha.pending" "ma952/raw/$arm.bin-sha"
done
for r in $(seq 0 3);do
 if (( r % 2 == 0 ));then arms=(base candidate);else arms=(candidate base);fi
 for arm in "${arms[@]}";do
  mark="ma952/raw/$r-$arm.log"
  if [ ! -f "$mark" ];then
   (cd ma952/"$arm";"../$arm.test" -test.v -test.short -test.run '^TestMA952GitConstruct$' -test.timeout=90s)>"$mark.pending" 2>&1
   mv "$mark.pending" "$mark"
  fi
 done
done
