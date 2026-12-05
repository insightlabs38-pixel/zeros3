#!/usr/bin/env bash
set -euo pipefail
for i in 1 2 3 4; do
 if ((i%2));then
  scope='stock scope scope-lazy'; report='stock report-features report-scratch report-both'; c=${CPU_1:-2}
 else
  scope='scope-lazy scope stock';report='report-both report-scratch report-features stock';c=${CPU_2:-5}
 fi
 for m in $scope;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA62Scope$' -test.benchmem -test.benchtime=120ms >"raw/bench-scope-$m-$i.txt"
 done
 for m in $report;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA62Report$' -test.benchmem -test.benchtime=120ms >"raw/bench-report-$m-$i.txt"
 done
done
