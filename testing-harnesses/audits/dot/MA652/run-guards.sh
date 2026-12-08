#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."; r="$PWD"; d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" TMPDIR="$r/ma650/ext4-tmp"
for a in base bulk;do
 (cd "ma652/guards/$a"; go test -c -o "../$a.test" zeros3.go guard_linux_test.go)> "ma652/guards/$a.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma652/guards/pin-$pin"; order=(base bulk alias);if test "$i" = 1;then order=(alias bulk base);fi
 for a in "${order[@]}";do v=$a; test "$v" != alias || v=base
 taskset -c "$pin" env GOMAXPROCS=1 "ma652/guards/$v.test" -test.v -test.run '^TestMA652OneVictimAndMixedFallback$' -test.count=2 >"ma652/guards/pin-$pin/$a.log" 2>&1
 done
done
