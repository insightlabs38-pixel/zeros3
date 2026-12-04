#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
mkdir -p logs
for r in 1 2 3 4 5; do
 if ((r%2));then order='stock selected skip sparse hash single other';else order='other single hash sparse skip selected stock';fi
 for a in $order;do
  ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA24(Build|Fold|ProjectionHash)$' -test.benchmem -test.benchtime=35ms -test.timeout=2m >"logs/$a.$r.bench"
 done
done
for a in stock selected skip sparse; do
 ./"$a.test" -test.v -test.run '^TestMA24Projection' -test.timeout=3m >"logs/$a-exact.log"
done
