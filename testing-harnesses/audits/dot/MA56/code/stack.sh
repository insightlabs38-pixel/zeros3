#!/bin/bash
set -euo pipefail
repo=${1:?repository}
for m in stack stackval stackseen splitreserve;do
 if [[ -x "tmp/$m.test" && -s "raw/native-$m.receipt" ]] && cmp -s raw/native-stock.receipt "raw/native-$m.receipt";then continue;fi
 bash code/native.sh "$repo" "$m"
done
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(splitreserve all stackseen stackval stack stock);else c=2;ms=(stock stack stackval stackseen all splitreserve);fi
 for m in "${ms[@]}";do
  what='Key'
  case "$m" in stock|all) what='(Key|Save)';;splitreserve) what='Save';;esac
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA56$what\$" -test.benchtime 190ms -test.benchmem >"raw/stack-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py stack >raw/stack-summary.tsv
python3 code/pairs.py stack >raw/stack-pairs.tsv
