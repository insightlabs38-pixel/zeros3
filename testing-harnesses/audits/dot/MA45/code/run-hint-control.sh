#!/bin/bash
set -euo pipefail
export GOMAXPROCS=1
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 1 ]; then order='stock hint'; else order='hint stock'; fi
 for m in $order; do
  mkdir -p "raw/hint-control/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA45Exec/(clustered|ascending|residual|literals)$/^(4096|65536)$' -test.benchmem -test.benchtime=155ms >"raw/hint-control/$m/$i.log"
 done
done
