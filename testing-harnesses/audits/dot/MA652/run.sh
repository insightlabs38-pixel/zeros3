#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for v in base bulk;do (cd "ma652/$v"; go test -c -o "../$v.test" zeros3.go ma652_linux_test.go)> "ma652/$v.compile.log" 2>&1; done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma652/pin-$pin"; order=(base bulk alias); if test "$i" = 1;then order=(alias bulk base);fi
 for a in "${order[@]}";do v=$a;test "$v" != alias || v=base; m=0;test "$v" != bulk || m=1
 (cd "ma652/$v"; MA652_BULK=$m GOMAXPROCS=1 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestMA652TrackedEvictionCost$' -test.count=3)>"ma652/pin-$pin/$a.log" 2>&1
 done
done
