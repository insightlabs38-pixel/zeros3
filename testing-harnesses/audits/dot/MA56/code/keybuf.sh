#!/bin/bash
set -euo pipefail
repo=${1:?repository}
bash code/native.sh "$repo" keybuf packed
for i in {1..4};do
 if ((i%2==0));then c=5;ms=(packed keybuf stock);else c=2;ms=(stock keybuf packed);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA56Save$' -test.benchtime 160ms -test.benchmem >"raw/keybuf-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py keybuf >raw/keybuf-summary.tsv
python3 code/pairs.py keybuf >raw/keybuf-pairs.tsv
