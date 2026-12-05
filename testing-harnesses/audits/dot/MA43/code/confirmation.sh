#!/bin/bash
set -euo pipefail
for ((i=0;i<200;i++));do
 if grep -qx PASS raw/window/rolling.3.rolling.log 2>/dev/null;then break;fi
 if grep -qE 'Traceback|FAIL|Error' raw/window-score.log;then exit 3;fi
 sleep 2
done
grep -qx PASS raw/window/rolling.3.rolling.log
mkdir -p raw/{warm,hold}
for v in stock combined rolling;do
 cp code/{warm_test,holdout_test}.go "variants/$v/"
 (cd "variants/$v";go test -c -o "warm.test")
 "variants/$v/warm.test" -test.run '^TestMA43MultiBaseHoldout$' -test.v -test.timeout=5m >"raw/hold/$v.log" 2>&1
 if [[ "$v" != stock ]];then
  diff -u <(grep -oE 'MA43HOLD .*' raw/hold/stock.log) <(grep -oE 'MA43HOLD .*' "raw/hold/$v.log")
 fi
done
for i in 1 2 3;do
 order=(stock combined rolling);if ((i==2));then order=(rolling combined stock);fi
 for v in "${order[@]}";do
  "variants/$v/warm.test" -test.run '^$' -test.bench '^BenchmarkMA43(WarmEnvelope|DemoteKernel)$' -test.benchmem -test.benchtime=5x -test.cpu=1 >"raw/warm/$i.$v.log" 2>&1
 done
done
