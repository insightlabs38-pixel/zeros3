#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=2;ms=(tree16fastcompact tree16fast tree16 stock);else c=5;ms=(stock tree16 tree16fast tree16fastcompact);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR36(Skew|Legacy)$' -test.benchtime 180ms -test.benchmem >"raw/legacy-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py legacy >raw/legacy-summary.tsv
python3 code/pairs.py legacy >raw/legacy-pairs.tsv
