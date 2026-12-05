#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(lookup merge verify reuse ret tomb all stock);else c=2;ms=(stock all tomb ret reuse verify merge lookup);fi
 for m in "${ms[@]}";do
  case "$m" in stock|all) what='(Tombs|Verify|Reuse|Query)';;tomb) what='Tombs';;ret|reuse) what='Reuse';;verify) what='Verify';;merge|lookup) what='Query';;esac
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA55$what\$" -test.benchtime 140ms -test.benchmem >"raw/bench-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py bench >raw/bench-summary.tsv
python3 code/pairs.py bench >raw/bench-pairs.tsv
