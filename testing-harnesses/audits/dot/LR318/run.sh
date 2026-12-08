#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
gofmt -w lr318/source/zeros3.go
(cd lr318/source; go test -c -o ../probe.test) >lr318/compile.log 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1; do
 pin="${cpus[i]}"; mkdir -p "lr318/pin-$pin"; order=(base bypass alias); if test "$i" = 1;then order=(alias bypass base);fi
 for a in "${order[@]}";do m=0;test "$a" != bypass || m=1
  (cd lr318/source; LR318_BYPASS=$m GOMAXPROCS=2 taskset -c "$pin" ../probe.test -test.v -test.run '^TestLR318NativeScanAdmission$' -test.count=2) >"lr318/pin-$pin/$a.log" 2>&1
 done
done
