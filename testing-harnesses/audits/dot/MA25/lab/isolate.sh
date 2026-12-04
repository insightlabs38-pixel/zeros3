#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
bash build.sh "$go" hint guard hintmul
for r in 1 2 3 4 5;do
 if ((r%2));then arms='stock hint guard hintmul all';else arms='all hintmul guard hint stock';fi
 for a in $arms;do
   ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA25(Hint|Projection)$' -test.benchmem -test.benchtime=60ms -test.timeout=2m >"raw/$a.$r.isolate"
 done
done
for a in hint guard hintmul;do
 ./"$a.test" -test.run '^TestMA25(HintMultiplicity|ExactProjectionJoin)$' -test.v -test.timeout=2m >"raw/$a-isolate.log"
done
