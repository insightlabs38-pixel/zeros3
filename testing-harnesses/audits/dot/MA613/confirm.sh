#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma613"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMEMLIMIT=2400MiB GOGC=72 GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$o/native";sha256sum -c "$o/native.source.sha256")
(cd "$o/base";sha256sum -c "$o/base.source.sha256")
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  order=(alias native base base native alias)
  if test "$i" = 1;then order=(base native alias alias native base);fi
  for j in "${!order[@]}";do
    arm="${order[j]}";v="$arm";test "$arm" != alias||v=base
    raw="$o/confirm-$((j<3?1:2))/pin-${cpus[i]}";mkdir -p "$raw"
    cd "$o/$v";bin="$o/$v.test"
    GOMAXPROCS=1 LR298_REVERSE=$((1-i)) taskset -c "${cpus[i]}" "$bin" -test.run '^TestLR298NativeRotationLocality$' -test.v -test.count=1 >"$raw/$arm.log" 2>&1
  done
done
