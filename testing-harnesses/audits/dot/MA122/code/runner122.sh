#!/usr/bin/env bash
set -euo pipefail
p="$d/ma122/tmp"; export GOMAXPROCS=1 GOGC=100
lanes=(base split split_budget split_hashlate split_budget_lazy split_budget_forecast split_budget_forecast_hashlate)
for r in 0 1 2; do
 for i in "${!lanes[@]}"; do
  m=${lanes[(i+r*2)%${#lanes[@]}]}
  for _ in $(seq 1 240); do [[ -x "$p/$m.test" ]] && break; grep -qs '^#' "$p/logs/build-$m.log" && { cat "$p/logs/build-$m.log"; exit 1; }; sleep 1; done
  if ((r==0)); then taskset -c 7 "$p/$m.test" -test.v -test.run '^TestMA122ResidentCap$' > "$p/logs/cap-$m.log"; fi
  taskset -c 7 "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA122Stage$' -test.benchmem -test.benchtime=70ms > "$p/logs/bench-$r-$m.log"
 done
done
