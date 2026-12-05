#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 case "$i" in 1)c=2;ms=(stock skip unroll fast b16 b128 combined);;
 2)c=5;ms=(combined b128 fast unroll skip stock b16);;
 3)c=2;ms=(unroll b16 stock combined skip b128 fast);;esac
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR35Build$' -test.benchmem -test.benchtime 100ms >"raw/build-$m-$i.txt"
 done
done
