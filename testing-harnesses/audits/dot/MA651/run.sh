#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
gofmt -w ma651/{stock,filtered}/zeros3.go
for a in stock filtered; do (cd "ma651/$a"; go test -c -o "../$a.test") >"ma651/$a.compile.log" 2>&1;done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1; do
 pin="${cpus[i]}"; mkdir -p "ma651/pin-$pin"; order=(stock filtered alias); if test "$i" = 1;then order=(alias filtered stock);fi
 for a in "${order[@]}"; do v=$a; test "$v" != alias || v=stock; m=0; test "$v" != filtered || m=1
  (cd "ma651/$v"; MA651_FILTER=$m GOMAXPROCS=2 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestMA651ExactNativeSchedule$' -test.count=1) >"ma651/pin-$pin/$a.log" 2>&1
 done
done
