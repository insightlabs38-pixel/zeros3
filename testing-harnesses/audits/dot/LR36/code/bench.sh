#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(tree16 tree heap stock);else c=2;ms=(stock heap tree tree16);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^Benchmark(MA54Compaction|LR36Skew)$' -test.benchtime 200ms -test.benchmem >"raw/bench-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py bench >raw/bench-summary.tsv
python3 code/pairs.py bench >raw/bench-pairs.tsv
