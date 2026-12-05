#!/bin/bash
set -euo pipefail
repo=${1:?repo}
bash code/native.sh "$repo" lazy reuse wholebound
for i in {1..4};do
 if ((i%2==0));then c=5;ms=(reuse lazy epoch seenmap stock);else c=2;ms=(stock seenmap epoch lazy reuse);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA57Invalidate$' -test.benchtime 190ms -test.benchmem >"raw/stamps-$m-$i.txt" 2>&1
 done
done
python3 code/pairs.py stamps >raw/stamps-pairs.tsv
for i in {1..4};do
 if ((i%2==0));then c=5;ms=(wholebound whole stock);else c=2;ms=(stock whole wholebound);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA57Read$' -test.benchtime 190ms -test.benchmem >"raw/touch-$m-$i.txt" 2>&1
 done
done
python3 code/pairs.py touch >raw/touch-pairs.tsv
