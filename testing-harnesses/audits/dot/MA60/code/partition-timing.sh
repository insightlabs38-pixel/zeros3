#!/usr/bin/env bash
set -euo pipefail
passes=$1
for ((i=1;i<=passes;i++));do
   if ((i%2)); then modes='stock flat owner combined'; c=2
   else modes='combined owner flat stock'; c=5; fi
   for m in $modes;do
      GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA60Partition$' -test.benchmem -test.benchtime=150ms >"raw/part-$m-$i.txt"
   done
done
