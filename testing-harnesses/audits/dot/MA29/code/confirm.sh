#!/usr/bin/env bash
set -euo pipefail
for cpu in 1 4; do
 for i in 1 2 3 4 5; do
  for v in $([[ $((i%2)) == 1 ]] && echo 'stock stream final' || echo 'final stream stock'); do
   GOMAXPROCS="$cpu" variants/native-$v.test -test.run '^$' -test.bench '^BenchmarkMA29Native$/^TAR$/^WarmWhole$' -test.benchtime=180x -test.benchmem -test.count=1 > "raw/tar${cpu}-$v-$i.log"
  done
 done
done
