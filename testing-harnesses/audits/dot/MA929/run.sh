#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma929/run.exit ] && [ "$(cat ma929/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma929/run.exit.tmp;mv ma929/run.exit.tmp ma929/run.exit' EXIT
test "$(cat ma925/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
printf '%s  %s\n' 891f229358f2adb18f39d9aed73d4a6de75fd14dc1c9bcbddfe8b2796f9afab3 ma849/archives/curl-8_10_1.tar.gz | sha256sum -c >ma929/raw/corpus-pin.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma929/tmp"
for arm in base candidate;do
 cp ma879/pristine/{go.mod,*_test.go} ma929/"$arm"/
 cp ma929/ma929_test.go ma929/"$arm"/
 if [ "$arm" = base ];then cp ma879/pristine/zeros3.go ma929/"$arm"/;else
  cp ma879/pristine/zeros3.go ma929/"$arm"/
  patch --batch --fuzz=0 -s -d ma929/"$arm" -p1 <ma925/df64-car-four-patch-stack.patch
  cmp ma929/"$arm"/zeros3.go ma925/source/zeros3.go
 fi
 (cd ma929/"$arm";go test -c -o "../$arm.test")>"ma929/raw/$arm.build.log" 2>&1
done
for r in $(seq 0 6);do
 if (( r % 2 == 0 ));then arms=(base candidate);else arms=(candidate base);fi
 for arm in "${arms[@]}";do
  mark="ma929/raw/$r-$arm.log"
  if [ ! -f "$mark" ];then
   (cd ma929/"$arm";"../$arm.test" -test.v -test.short -test.run '^TestMA929Stack$' -test.timeout=90s)>"$mark.pending" 2>&1
   mv "$mark.pending" "$mark"
  fi
 done
done
