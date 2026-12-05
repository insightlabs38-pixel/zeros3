#!/bin/bash
set -euo pipefail
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(scale prealloc stock);else c=2;ms=(stock prealloc scale);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkLR37Load$' -test.benchtime 180ms -test.benchmem >"raw/load-$m-$i.txt" 2>&1
 done
done
python3 code/load-summary.py >raw/load-summary.tsv
