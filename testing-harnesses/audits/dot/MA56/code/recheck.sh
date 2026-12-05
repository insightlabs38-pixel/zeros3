#!/bin/bash
set -euo pipefail
for i in 1 2 3 4 5;do
 if ((i%2==0));then c=5;ms=(selected stock);else c=2;ms=(stock selected);fi
 for m in "${ms[@]}";do
  w=$(mktemp -d "$PWD/tmp/ma56-warm.XXXXXXXX")
  cp -a tmp/fixtures/. "$w/"
  MA56_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA56(Key|Save|Native|Prefix)$' -test.benchtime 300ms -test.benchmem >"raw/recheck-$m-$i.txt" 2>&1
  rm -rf -- "$w"
 done
done
python3 code/summarize.py recheck >raw/recheck-summary.tsv
python3 code/pairs.py recheck >raw/recheck-pairs.tsv
