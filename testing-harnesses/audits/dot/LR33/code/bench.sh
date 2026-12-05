#!/bin/bash
set -euo pipefail
for rep in 1 2 3; do
  case "$rep" in
    1) cpu=2; modes=(base merge bound binary);;
    2) cpu=5; modes=(binary bound merge base);;
    3) cpu=2; modes=(merge base binary bound);;
  esac
  for m in "${modes[@]}"; do
    GOMAXPROCS=1 taskset -c "$cpu" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR33$' -test.benchmem -test.benchtime 85ms >"raw/bench-$m-$rep.txt"
  done
done
