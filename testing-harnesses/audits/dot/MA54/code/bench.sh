#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(merge bin memo visit roots all stock);else c=2;ms=(stock all roots visit memo bin merge);fi
 for m in "${ms[@]}";do
  case "$m" in stock|all) what='(Catalog|Compaction|Journal)';; roots|memo) what='Catalog';; visit|merge) what='Compaction';; bin) what='Journal';;esac
  w=$(mktemp -d "$PWD/tmp/ma54-bench.XXXXXXXX")
  cp -a tmp/fixtures/. "$w/"
  MA54_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA54$what\$" -test.benchtime 140ms -test.benchmem >"raw/bench-$m-$i.txt" 2>&1
  rm -rf -- "$w"
 done
done
python3 code/summarize.py bench >raw/bench-summary.tsv
python3 code/pairs.py >raw/bench-pairs.tsv
