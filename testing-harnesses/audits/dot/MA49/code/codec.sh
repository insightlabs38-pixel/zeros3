#!/bin/bash
set -euo pipefail
bash code/prepare.sh stock compressor
for i in 1 2 3;do
 case "$i" in 1) cpu=2; modes=(stock compressor);;2)cpu=5;modes=(compressor stock);;3)cpu=2;modes=(stock compressor);;esac
 for m in "${modes[@]}";do
  GOMAXPROCS=1 taskset -c "$cpu" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA49Best$' -test.benchmem -test.benchtime 160ms >"raw/codec-$m-$i.txt"
 done
done
python3 code/summarize.py codec >raw/codec.tsv
