#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"
source "$p/code/inputs121.sh"
export MA116_INPUTS="$MA121_BENCH" GOMAXPROCS=1 GOGC=100
modes=(base count scratch recycle simple count_scratch count_scratch_simple mark count_scratch_mark)
for r in 0 1 2; do
 for j in "${!modes[@]}"; do
  m="${modes[(j+3*r)%${#modes[@]}]}"
  for _ in $(seq 1 240); do [[ -x "$p/$m.test" ]] && break; sleep 1; done
  taskset -c 8 "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA121Stages$' -test.benchtime=70ms -test.benchmem > "$p/logs/bench-$r-$m.log"
 done
done
