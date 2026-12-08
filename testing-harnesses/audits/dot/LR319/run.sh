#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR319_CORPUS="$r/ma649/corpus"
(cd ma649;sha256sum -c corpus.sha256)>lr319/corpus.log
cd lr319/source
go test -c -o ../probe.test >../compile.log 2>&1
cd "$r"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "lr319/pin-$pin"; order=(base bypass alias); if test "$i" = 1;then order=(alias bypass base);fi
 for a in "${order[@]}";do m=0; test "$a" != bypass || m=1
 (cd lr319/source; LR319_BYPASS=$m GOMAXPROCS=2 taskset -c "$pin" ../probe.test -test.v -test.run '^TestLR319NativeDifferentPackMix$' -test.count=2) >"lr319/pin-$pin/$a.log" 2>&1
 done
done
