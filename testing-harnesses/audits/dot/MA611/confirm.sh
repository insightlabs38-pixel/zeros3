#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma611";control="$r/ma609"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$o/native";sha256sum -c "$o/native.source.sha256")
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  raw="$o/confirm/pin-${cpus[i]}-retire";mkdir -p "$raw"
  order=(alias native base base native alias)
  if test "$i" = 1;then order=(base native alias alias native base);fi
  for arm in "${order[@]}";do
    cd "$control/native";bin="$control/native.test"
    if test "$arm" = native;then cd "$o/native";bin="$o/native.test";fi
    GOMAXPROCS=1 MA609_PROFILE="$raw/$arm.pprof" MA609_MODE=retire taskset -c "${cpus[i]}" "$bin" -test.run '^TestMA609PostRetirementAttribution$' -test.v -test.count=1 >>"$raw/$arm.log" 2>&1
  done
done
