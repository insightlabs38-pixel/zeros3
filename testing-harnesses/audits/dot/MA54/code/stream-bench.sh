#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=2;ms=(visitstream stream merge visit stock);else c=5;ms=(stock visit merge stream visitstream);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA54Compaction$' -test.benchtime 180ms -test.benchmem >"raw/stream-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py stream >raw/stream-summary.tsv
python3 code/pairs.py stream >raw/stream-pairs.tsv
