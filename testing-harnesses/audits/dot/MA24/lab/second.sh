#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
bash build.sh "$go" stock ordered combined
for r in 1 2 3 4 5;do
 if ((r%2));then order='stock ordered combined';else order='combined ordered stock';fi
 for a in $order;do
  ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA24(Build|Fold|ProjectionHash)$' -test.benchmem -test.benchtime=50ms -test.timeout=2m >"logs/$a.$r.second"
 done
done
for a in stock ordered combined;do
 MA24_PROJECT_PATHS="$PWD/project-paths.txt" ./"$a.test" -test.v -test.run '^TestMA24Projection' -test.timeout=3m >"logs/$a-second-exact.log"
done
