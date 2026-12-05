#!/usr/bin/env bash
set -euo pipefail
for i in {1..4};do
 if ((i%2)); then modes='stock contract expand combined';c=2;else modes='combined expand contract stock';c=5;fi
 for m in $modes;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA61Edmonds$' -test.benchmem -test.benchtime=170ms >"raw/bench-$m-$i.txt"
 done
done
