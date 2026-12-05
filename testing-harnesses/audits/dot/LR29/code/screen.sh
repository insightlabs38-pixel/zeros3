#!/bin/bash
set -euo pipefail
mkdir -p raw/{exact,screen}
for v in stock requested ring sparse; do
 cp code/native_test.go "variants/$v/"
 (cd "variants/$v"; go test -c -o "$v.test")
 if [[ "$v" == stock && -s raw/stock-native.log ]]; then
  cp raw/stock-native.log raw/exact/stock.log
 else
  "variants/$v/$v.test" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >"raw/exact/$v.log"
 fi
done
for v in stock requested ring sparse; do
 for h in http-fast http-dense; do
  LR29_HOLDOUT="$h" "variants/$v/$v.test" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >"raw/exact/$v-$h.log"
 done
done
for pair in stock:requested requested:ring ring:sparse; do
 base=${pair%%:*}; cand=${pair##*:}
 for i in 1 2 3; do
  order=("$base" "$cand"); if ((i%2==0)); then order=("$cand" "$base"); fi
  for v in "${order[@]}"; do
   LR29_FAMILY=nginx "variants/$v/$v.test" -test.run '^$' -test.bench '^BenchmarkLR29Native$/^nginx$/^(model|mixed|explicit)$/^(25|75)$/^4096$' \
    -test.benchtime=2x -test.benchmem -test.count=1 -test.cpu=3 >"raw/screen/$cand.$i.$v.log"
  done
 done
done
