#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 case "$i" in
  1)c=5;ms=(stock period pagecycle paged);;
  2)c=2;ms=(pagecycle paged stock period);;
  3)c=5;ms=(period stock paged pagecycle);;
 esac
 for out in "${ms[@]}";do
  m="$out"
  if [ "$out" = pagecycle ];then m=paged-period;fi
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR35Build$/^(N65536|N524288)$/^(random|repeated|nginx|lua)$' -test.benchmem -test.benchtime 130ms >"raw/cycle-$out-$i.txt"
 done
done
python3 code/summarize.py cycle >raw/cycle-summary.tsv
