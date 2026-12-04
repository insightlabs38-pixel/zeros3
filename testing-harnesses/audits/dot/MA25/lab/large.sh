#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
for k in 1 2 3 4 5;do
 if ((k%2));then order='stock all';else order='all stock';fi
 for a in $order;do
  ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA25Snapshot/(16384|65536)/true$' -test.benchtime=3x -test.benchmem -test.timeout=2m >"raw/$a.$k.large"
 done
done
python3 paired.py large stock all >large-paired.tsv
python3 summary.py large >large.tsv
