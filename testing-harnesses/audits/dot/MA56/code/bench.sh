#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then c=5;ms=(reserve presize split value seen scratch all stock);else c=2;ms=(stock all scratch seen value split presize reserve);fi
 for m in "${ms[@]}";do
  case "$m" in stock|all) what='(Key|Save|Native)';;scratch|seen|value) what='Key';;split|presize|reserve) what='Save';;esac
  w=$(mktemp -d "$PWD/tmp/ma56-warm.XXXXXXXX")
  cp -a tmp/fixtures/. "$w/"
  MA56_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA56$what\$" -test.benchtime 160ms -test.benchmem >"raw/bench-$m-$i.txt" 2>&1
  rm -rf -- "$w"
 done
done
python3 code/summarize.py bench >raw/bench-summary.tsv
python3 code/pairs.py bench >raw/bench-pairs.tsv
