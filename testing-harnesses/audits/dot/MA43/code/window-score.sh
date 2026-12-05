#!/bin/bash
set -euo pipefail
mkdir -p raw/{window,window-exact}
for ((i=0;i<200;i++));do
 if grep -qx PASS raw/screen/combined.3.combined.log 2>/dev/null;then break;fi
 if grep -qE 'Traceback|FAIL|Error' raw/screen.log;then exit 3;fi
 sleep 2
done
grep -qx PASS raw/screen/combined.3.combined.log
for v in counts rolling; do
 mkdir -p "variants/$v"
 cp variants/stock/{go.mod,frame_test.go} code/window_oracle_test.go "variants/$v/"
 python3 code/window.py variants/stock/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 (cd "variants/$v";go test -c -o "$v.test")
 "variants/$v/$v.test" -test.run '^(TestMA43Exact|TestMA43WindowOracle)$' -test.v -test.timeout=5m >"raw/window-exact/$v.log" 2>&1
 diff -u <(grep -oE 'MA43 .*' raw/stock-exact.log) <(grep -oE 'MA43 .*' "raw/window-exact/$v.log")
 for i in 1 2 3;do
  order=(stock "$v");if ((i==2));then order=("$v" stock);fi
  for lane in "${order[@]}";do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA43Encode$/^.*$/^(dict|window)$' -test.benchmem -test.benchtime=2x -test.cpu=3 >"raw/window/$v.$i.$lane.log" 2>&1
  done
 done
done
