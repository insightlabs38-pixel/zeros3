#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 if [ "$i" = 2 ];then
    c=2;ms=(all read write ordinal sorted cost scope stock)
 else
    c=5;ms=(stock scope cost sorted ordinal write read all)
 fi
 for m in "${ms[@]}";do
  case "$m" in
   stock|all) what='(Available|Copy|Cost|Virtual|Posting|OpenPosting)' ;;
   cost) what='Cost';;
   scope) what='(Available|Copy)';;
   sorted|ordinal) what='Virtual';;
   write) what='Posting';;
   read) what='OpenPosting';;
  esac
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA53$what\$" -test.benchtime 120ms -test.benchmem >"raw/bench-$m-$i.txt" 2>&1
 done
done
python3 code/summarize.py bench >raw/bench-summary.tsv
python3 code/pairs.py >raw/bench-pairs.tsv
