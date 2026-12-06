#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"
export MA116_INPUTS="$d/lr71/tmp/inputs/FSharp.Core-8.0.403.dll:$d/lr71/tmp/inputs/FSharp.Core-10.0.100.dll" GOMAXPROCS=1 GOGC=100
# The high-spill controls use a separate worker and do not contribute to the 4-family micro timings.
for r in 0 1 2; do
 for m in base scratch recycle count_scratch; do
  for _ in $(seq 1 160); do [[ -x "$p/$m.test" ]] && break; sleep 1; done
  taskset -c 7 "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA121Stages$' -test.benchtime=100ms -test.benchmem > "$p/logs/bench-spill$r-$m.log"
 done
done
