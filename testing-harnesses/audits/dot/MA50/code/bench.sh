#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 case "$i" in 1) c=2; modes=(stock stream bucket);natives=(stock combined);;
 2) c=5;modes=(bucket stock stream);natives=(combined stock);;
 3) c=2;modes=(stream bucket stock);natives=(stock combined);;esac
 for m in "${modes[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA50Order$' -test.benchmem -test.benchtime 80ms >"raw/order-$m-$i.txt"
 done
 for m in "${natives[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkMA50(Materialize|Storage)$' -test.benchmem -test.benchtime 2x >"raw/nativebench-$m-$i.txt"
 done
done
