#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 case "$i" in 1)c=2; ms=(stock discover);;2)c=5;ms=(discover stock);;3)c=2;ms=(stock discover);;esac
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA52Membership$' -test.benchmem -test.benchtime 100ms >"raw/member-$m-$i.txt"
 done
done
