#!/usr/bin/env bash
set -euo pipefail
for i in 1 2 3 4;do
 if ((i%2));then
   wire='stock ids-encode ids-decode layout selected'; feature='stock feature-hint feature-exact'; c=${CPU_1:-6}
 else
   wire='selected layout ids-decode ids-encode stock'; feature='feature-exact feature-hint stock'; c=${CPU_2:-7}
 fi
 for m in $wire;do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA64(NodeWire|Layout)$' -test.benchmem -test.benchtime=100ms >"raw/bench-wire-$m-$i.txt"
 done
 for m in $feature;do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA64Features$' -test.benchmem -test.benchtime=100ms >"raw/bench-feature-$m-$i.txt"
 done
done
