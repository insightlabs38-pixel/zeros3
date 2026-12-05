#!/bin/bash
set -euo pipefail
export GOMAXPROCS=1
mkdir -p raw/cursor
for i in 1 2 3 4 5 6; do
 if [ $((i%2)) = 0 ]; then order='sample8fast stock'; else order='stock sample8fast'; fi
 for m in $order; do
  mkdir -p "raw/cursor/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench '^BenchmarkLR31Native/(tiny|small|large)$/^cursor4KiB$' -test.benchtime=180ms -test.benchmem >"raw/cursor/$m/$i.log"
 done
done
for m in stock sample8fast; do python3 code/receipt.py "raw/cursor/$m" >"raw/cursor-$m.csv"; done
