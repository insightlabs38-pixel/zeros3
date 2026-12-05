#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(readscratch lookup merge stock);else c=2;ms=(stock merge lookup readscratch);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA55Query$' -test.benchtime 180ms -test.benchmem >"raw/query-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py query >raw/query-summary.tsv
python3 code/pairs.py query >raw/query-pairs.tsv
