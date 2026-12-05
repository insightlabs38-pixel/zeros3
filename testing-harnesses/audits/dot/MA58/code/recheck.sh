#!/bin/bash
set -euo pipefail
fixture=${1:?prepared native fixture}
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(selected stock);else c=2;ms=(stock selected);fi
 for m in "${ms[@]}";do
  w=$(mktemp -d "$PWD/tmp/ma58-model.XXXXXXXX")
  cp -a "$fixture"/. "$w/"
  MA58_NATIVE_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA58(Build|Rank)$' -test.benchtime 260ms -test.benchmem >"raw/recheck-$m-$i.txt"
  rm -rf -- "$w"
 done
done
python3 code/pairs.py recheck >raw/recheck-pairs.tsv
