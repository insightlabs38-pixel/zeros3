#!/bin/bash
set -euo pipefail
mkdir -p raw/compact24
(cd variants/compact24; go test -c -o compact24.test)
c=variants/compact24/compact24.test
"$c" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >raw/compact24/exact.log
for h in http-fast http-dense;do
 LR29_HOLDOUT="$h" "$c" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >"raw/compact24/exact-$h.log"
done
for i in 1 2 3;do
 order=(ring compact24);if ((i%2==0));then order=(compact24 ring);fi
 for v in "${order[@]}";do
  b="variants/$v/$v.test"
  LR29_FAMILY=nginx "$b" -test.run '^$' -test.bench '^BenchmarkLR29Native$/^nginx$/^model$/^(25|75)$/^4096$' -test.benchtime=3x -test.benchmem -test.count=1 -test.cpu=3 >"raw/compact24/$i.$v.log"
 done
done
