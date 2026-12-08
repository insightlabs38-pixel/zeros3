#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ma654/source;go test -c -o ../screen.test)>ma654/compile.log 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma654/pin-$pin"; order=(base reuse alias); if test "$i" = 1;then order=(alias reuse base);fi
 for a in "${order[@]}";do m=0;test "$a" != reuse || m=1
 (cd ma654/source; MA654_REUSE=$m GOMAXPROCS=2 taskset -c "$pin" ../screen.test -test.v -test.run '^TestMA654NativeVerificationScratch$' -test.count=2) >"ma654/pin-$pin/$a.log" 2>&1
 done
done
