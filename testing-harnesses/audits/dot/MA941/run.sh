#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma941/run.exit ] && [ "$(cat ma941/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma941/run.exit.tmp;mv ma941/run.exit.tmp ma941/run.exit' EXIT
test "$(cat ma939/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c lr-git-semantic/raw/pack-checksums.txt >ma941/raw/corpus-pins.txt
printf '%s\n' '0747085f71a44c9e3e431429e30e4ea9cecb435dafa58db87509cd61447862b3  ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack' | sha256sum -c >>ma941/raw/corpus-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma941/tmp"
for arm in base candidate;do
 cp ma879/pristine/{go.mod,*_test.go} ma941/"$arm"/
 cp ma941/ma941_test.go ma941/"$arm"/
 if [ "$arm" = base ];then cp ma939/source/zeros3.go ma941/"$arm"/;else
  python ma941/generate.py
 fi
 (cd ma941/"$arm";go test -c -o "../$arm.test")>"ma941/raw/$arm.build.log" 2>&1
done
for r in $(seq 0 3);do
 if (( r % 2 == 0 ));then arms=(base candidate);else arms=(candidate base);fi
 for arm in "${arms[@]}";do
  mark="ma941/raw/$r-$arm.log"
  if [ ! -f "$mark" ];then
   (cd ma941/"$arm";"../$arm.test" -test.v -test.short -test.run '^TestMA941GitConstruct$' -test.timeout=90s)>"$mark.pending" 2>&1
   mv "$mark.pending" "$mark"
  fi
 done
done
