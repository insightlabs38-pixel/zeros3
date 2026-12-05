#!/bin/bash
set -euo pipefail
mkdir -p raw/{exact,meta,native}
for v in stock uv lazy narrow tables combined; do
 cp code/meta_test.go "variants/$v/"
 (cd "variants/$v";go test -c -o "$v.test")
 "variants/$v/$v.test" -test.run '^(TestLR29Native|TestMA41CanonicalWidths)$' -test.v -test.timeout=6m >"raw/exact/$v.log"
done
for v in uv lazy narrow tables combined; do
 for i in 1 2 3;do
  order=(stock "$v");if ((i==2));then order=("$v" stock);fi
  for lane in "${order[@]}"; do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA41Metadata$' -test.benchtime=300x -test.benchmem -test.cpu=3 >"raw/meta/$v.$i.$lane.log"
   if [[ "$v" == narrow || "$v" == combined ]];then
    LR29_FAMILY=nginx "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkLR29Native$/^nginx$/^(explicit|mixed|model)$/^(25|75)$/^(4096|65536)$' -test.benchtime=2x -test.benchmem -test.cpu=3 >"raw/native/$v.$i.$lane.log"
   fi
  done
 done
done
