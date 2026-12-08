#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR320_CORPUS="$r/lr320/corpus"
(cd lr320;sha256sum -c corpus.sha256)>lr320/corpus.log
for v in base candidate;do (cd "lr320/$v";go test -c -o "../$v.test")>"lr320/$v.compile.log" 2>&1;done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "lr320/pin-$pin"; order=(base candidate alias); if test "$i" = 1;then order=(alias candidate base);fi
 for a in "${order[@]}";do v=$a;m=0;test "$v" != alias || v=base;test "$v" != candidate || m=1
 (cd "lr320/$v"; LR320_CANDIDATE=$m GOMAXPROCS=2 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestLR320NativeDifferentPackMix$' -test.count=2)>"lr320/pin-$pin/$a.log" 2>&1
 done
done
