#!/bin/bash
set -euo pipefail
mapfile -t fixtures <tmp/fixtures.paths
for i in 1 2 3;do
 case "$i" in
  1) c=2;ms=(baseline capint project saturate);natives=(baseline project saturate);;
  2) c=5;ms=(saturate project baseline capint);natives=(saturate baseline project);;
  3) c=2;ms=(capint saturate project baseline);natives=(project saturate baseline);;
 esac
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR34Ownership$' -test.benchmem -test.benchtime 100ms >"raw/kernel-$m-$i.txt"
 done
 for lane in 0 1;do
  case "$lane" in 0) shape=thin;;1)shape=wide;;esac
  for m in "${natives[@]}";do
   run=$(mktemp -d "$PWD/tmp/bench-store.XXXXXXXX")
   cp -a "${fixtures[$lane]}/group-true" "$run/"
   LR34_NATIVE_FIXTURE="$run" GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkLR34NativeRebase$' -test.benchmem -test.benchtime 4x >"raw/native-$m-$shape-$i.txt"
   rm -rf -- "$run"
  done
 done
done
