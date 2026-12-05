#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(selected stock);else c=2;ms=(stock selected);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA55(Tombs|Verify|Reuse|Query)$' -test.benchtime 170ms -test.benchmem >"raw/recheck-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py recheck >raw/recheck-summary.tsv
python3 code/pairs.py recheck >raw/recheck-pairs.tsv
