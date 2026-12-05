#!/bin/bash
set -euo pipefail
repo=${1:?repository}
cp code/prefix_test.go full/ma56_prefix_test.go
for m in stock split prefix;do
 bash code/native.sh "$repo" "$m"
 "tmp/$m.test" -test.v -test.count=1 -test.timeout 8m -test.run '^TestMA56SavePrefixExact$' >"raw/prefix-exact-$m.txt" 2>&1
 grep -oE 'MA56PREFIX .*' "raw/prefix-exact-$m.txt" >"raw/prefix-exact-$m.receipt"
 cmp raw/prefix-exact-stock.receipt "raw/prefix-exact-$m.receipt"
done
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(prefix split stock);else c=2;ms=(stock split prefix);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA56Prefix$' -test.benchtime 180ms -test.benchmem >"raw/prefix-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py prefix >raw/prefix-summary.tsv
python3 code/pairs.py prefix >raw/prefix-pairs.tsv
python3 code/pairs.py prefix split >raw/prefix-vs-split.tsv
