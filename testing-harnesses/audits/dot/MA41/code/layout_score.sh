#!/bin/bash
set -euo pipefail
mkdir -p raw/layout
for v in capacity headers layout-all; do
 mkdir -p "variants/$v"
 cp variants/stock/{go.mod,native_test.go} "variants/$v/"
 cp code/meta_test.go "variants/$v/"
 python3 code/layout_variant.py variants/stock/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 (cd "variants/$v"; go test -c -o "$v.test")
 for holdout in http-fast http-dense; do
  LR29_HOLDOUT=$holdout "variants/$v/$v.test" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >"raw/layout/$v.$holdout.exact.log"
 done
 for i in 1 2 3; do
  order=(stock "$v"); if ((i==2)); then order=("$v" stock); fi
  for lane in "${order[@]}"; do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA41Metadata$/^cold-seeker$' -test.benchtime=600x -test.benchmem -test.cpu=3 >"raw/layout/$v.$i.$lane.log"
  done
 done
done
