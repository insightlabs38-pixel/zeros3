#!/bin/bash
set -euo pipefail
grep -qx PASS raw/stock-exact.log
mkdir -p raw/{screen,exact}
for v in encode decode decode-bounded path same dict enum combined;do
 mkdir -p "variants/$v"
 cp variants/stock/{go.mod,body_test.go} "variants/$v/"
 python3 code/variants.py variants/stock/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 (cd "variants/$v";go test -c -o "$v.test")
 "variants/$v/$v.test" -test.run '^TestMA44(Exact|Enumerate)$' -test.v -test.timeout=5m >"raw/exact/$v.log" 2>&1
 diff -u <(grep -oE 'MA44 .*' raw/stock-exact.log) <(grep -oE 'MA44 .*' "raw/exact/$v.log")
 case "$v" in
  encode) scope='^BenchmarkMA44$/^(pin-.*|delta-64|rep)$/^marshal$';;
  decode*) scope='^BenchmarkMA44$/^(pin-.*|delta-64|rep)$/^parse$';;
  path) scope='^BenchmarkMA44$/^path$';;
  same) scope='^BenchmarkMA44$/^different-generation$';;
  dict) scope='^BenchmarkMA44$/^dictionary$';;
  enum) scope='^BenchmarkMA44$/^list-.*$';;
  *) scope='^BenchmarkMA44$';;
 esac
 for i in 1 2 3;do
  order=(stock "$v");if ((i==2));then order=("$v" stock);fi
  for lane in "${order[@]}";do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench "$scope" -test.benchmem -test.benchtime=50x -test.cpu=3 >"raw/screen/$v.$i.$lane.log" 2>&1
  done
 done
done
