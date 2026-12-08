#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma622";gold="$r/ma616"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$o/base";sha256sum -c "$o/base.source.sha256")
(cd "$o/native";sha256sum -c "$o/native.source.sha256")
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/confirm/pin-${cpus[i]}";mkdir -p "$raw"
 order=(alias native base)
 if test "$i" = 1;then order=(base native alias);fi
 for a in "${order[@]}";do
  v="$a";test "$v" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=1 MA620_GOLD="$gold/gold" MA620_REVERSE=$((1-i)) taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA620FullDryRunPaired$' -test.count=1 >"$raw/$a.log" 2>&1
 done
done
