#!/bin/bash
set -euo pipefail
for ((i=0;i<220;i++));do
 if grep -Eq '^[a-f0-9]{64}  zeros3.go$' raw/qualify.log 2>/dev/null;then break;fi
 if grep -qE '^FAIL|build failed' raw/qualify.log 2>/dev/null;then exit 3;fi
 sleep 2
done
grep -Eq '^[a-f0-9]{64}  zeros3.go$' raw/qualify.log
cp variants/stock/go.mod code/body_test.go variants/selected/
(cd variants/selected; go test -c -o selected.test)
mkdir -p raw/final
for i in 1 2 3;do
 order=(stock selected);if ((i==2));then order=(selected stock);fi
 for v in "${order[@]}";do
  exe="variants/$v/$v.test"
  {
   "$exe" -test.run '^$' -test.bench '^BenchmarkMA44$/^pin-8192$/^(marshal|parse)$' -test.benchmem -test.benchtime=100x -test.cpu=1
   "$exe" -test.run '^$' -test.bench '^BenchmarkMA44$/^path$' -test.benchmem -test.benchtime=20000x -test.cpu=1
  } >"raw/final/selected.$i.$v.log" 2>&1
 done
done
python3 code/summarize.py raw final >raw/final-summary.csv
