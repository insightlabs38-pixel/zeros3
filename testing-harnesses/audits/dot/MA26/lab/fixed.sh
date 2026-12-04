#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off MA26_JOURNALS="$PWD/journals"
for r in 1 2 3 4 5;do
 if ((r%2));then order='stock rightcap';else order='rightcap stock';fi
 for a in $order;do
  ./extra-"$a.test" -test.run '^$' -test.bench '^BenchmarkMA26JournalInspect/(64|8192)/true$' -test.benchmem -test.benchtime=8x -test.timeout=2m >"raw/$a.$r.fixed"
 done
done
python3 summary.py fixed >fixed.tsv
