#!/bin/bash
set -euo pipefail
for i in 1 2 3; do
 case "$i" in
  1) c=5; modes=(stock refine convert cost pin serial combined);;
  2) c=2; modes=(combined serial pin cost convert refine stock);;
  3) c=5; modes=(pin cost stock convert combined serial refine);;
 esac
 for mode in "${modes[@]}";do
  case "$mode" in
   refine) b='^BenchmarkMA49(Refine|Best)$';;
   cost|pin) b='^BenchmarkMA49(Price|Best)$';;
   convert|serial) b='^BenchmarkMA49Best$';;
   *) b='^BenchmarkMA49';;
  esac
  GOMAXPROCS=1 taskset -c "$c" "tmp/$mode.test" -test.run '^$' -test.bench "$b" -test.benchmem -test.benchtime 90ms >"raw/bench-$mode-$i.txt"
 done
done
