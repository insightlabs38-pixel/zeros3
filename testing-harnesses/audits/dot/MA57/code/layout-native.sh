#!/bin/bash
set -euo pipefail
repo=${1:?repo}
bash code/native.sh "$repo" layout
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(bitset reference);else c=2;ms=(reference bitset);fi
 for m in "${ms[@]}";do
  MA57_LAYOUT_NATIVE="$m" GOMAXPROCS=1 taskset -c "$c" tmp/layout.test -test.run '^$' -test.bench '^BenchmarkMA57NativeLayout$' -test.benchtime 160ms -test.benchmem >"raw/nativeLayout-$m-$i.txt"
 done
done
python3 code/pairs.py nativeLayout reference >raw/nativeLayout-pairs.tsv
