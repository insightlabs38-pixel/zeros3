#!/bin/bash
set -euo pipefail
mkdir -p raw/origins
cp code/meta_test.go variants/origins/
(cd variants/origins; go test -c -o origins.test)
variants/origins/origins.test -test.run '^TestLR29Native$' -test.v -test.timeout=6m >raw/origins/exact.log
for i in 1 2 3; do
 order=(stock origins);if ((i==2));then order=(origins stock);fi
 for v in "${order[@]}";do
   "variants/$v/$v.test" -test.run '^$' -test.bench '^BenchmarkMA41Metadata$' -test.benchtime=500x -test.benchmem -test.cpu=3 >"raw/origins/$i.$v.log"
 done
done
