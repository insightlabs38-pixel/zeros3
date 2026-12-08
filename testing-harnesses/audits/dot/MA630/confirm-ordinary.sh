#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma630";gold="$r/ma616/gold"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$gold";sha256sum -c "$r/ma616/gold.sha256") >"$o/ordinary-seed.log"
mapfile -t cpu < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 out="$o/ordinary-${cpu[i]}";mkdir -p "$out"
 order=(base native native alias)
 if test "$i" = 1;then order=(native alias base native);fi
 idx=0
 for arm in "${order[@]}";do
  a="$arm";test "$a" != alias||a=base
  cd "$o/$a"
  taskset -c "${cpu[i]}" env GOMAXPROCS=1 MA620_GOLD="$gold" "$o/$a.test" -test.v -test.run '^TestMA620FullDryRunPaired$/^ordinary$' -test.count=1 >"$out/$idx-$arm.log" 2>&1
  idx=$((idx+1))
 done
 for a in base native;do
  cd "$o/$a"
  taskset -c "${cpu[i]}" env GOMAXPROCS=1 MA620_REVERSE=$i "$o/$a.test" -test.v -test.run '^TestMA626TinyAttribution$' -test.count=1 >"$out/$a-tiny.log" 2>&1
 done
done
