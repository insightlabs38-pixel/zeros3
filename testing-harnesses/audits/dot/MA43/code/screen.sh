#!/bin/bash
set -euo pipefail
mkdir -p raw/{exact,screen}
grep -qx PASS raw/stock-exact.log
for v in flag demote dict-cap dict-writer dict-index combined; do
 mkdir -p "variants/$v"
 cp variants/stock/{go.mod,frame_test.go} "variants/$v/"
 python3 code/variants.py variants/stock/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 (cd "variants/$v"; go test -c -o "$v.test")
 "variants/$v/$v.test" -test.run '^TestMA43Exact$' -test.v -test.timeout=5m >"raw/exact/$v.log" 2>&1
 diff -u <(grep -oE 'MA43 .*' raw/stock-exact.log) <(grep -oE 'MA43 .*' "raw/exact/$v.log")
 case "$v" in
  flag|demote) shape='^(off|residual)$';;
  dict-*) shape='^(dict|window|alternate)$';;
  *) shape='.*';;
 esac
 for i in 1 2 3; do
  order=(stock "$v"); if ((i==2)); then order=("$v" stock); fi
  for lane in "${order[@]}"; do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench "^BenchmarkMA43Encode$/^.*$/$shape" -test.benchmem -test.benchtime=2x -test.cpu=3 >"raw/screen/$v.$i.$lane.log" 2>&1
  done
 done
done
