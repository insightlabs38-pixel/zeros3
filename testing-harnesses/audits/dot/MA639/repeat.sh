#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma639"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOMAXPROCS=1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"
 order=(native alias base native base alias);if test "$i" = 1;then order=(alias base native base alias native);fi
 j=0
 for a in "${order[@]}";do
  if test "$a" = native;then b="$o/native.test";cd "$o/native";else b="$r/ma638/native.test";cd "$r/ma638/native";fi
  taskset -c "$pin" "$b" -test.v -test.run '^TestMA638RemoteDiskPressure$/files-768/pressure-true$' -test.count=4 >>"$o/pin-$pin/repeat-$a.log" 2>&1
  j=$((j+1))
 done
done
