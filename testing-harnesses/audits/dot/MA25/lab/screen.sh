#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
mkdir -p raw
for r in 1 2 3 4 5;do
 if ((r%2));then order='stock all sorted grown';else order='grown sorted all stock';fi
 for a in $order;do
  ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA25(Hint|Snapshot|NativeLength|Projection)$' -test.benchmem -test.benchtime=45ms -test.timeout=3m >"raw/$a.$r.bench"
 done
done
for a in stock all sorted grown;do
 ./"$a.test" -test.run '^TestMA25' -test.v -test.timeout=3m >"raw/$a-exact.log"
done
