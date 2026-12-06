#!/usr/bin/env bash
set -euo pipefail
p="$d/ma122/tmp"
for m in base slab direct; do
  for _ in $(seq 1 240); do test -x "$p/index_$m.test" && break; sleep 1; done
  GOGC=100 taskset -c 5,6 "$p/index_$m.test" -test.v -test.run '^TestMA122IndexGeometry$' > "$p/logs/index-$m.log"
  [[ $m == base ]] || diff -u <(grep '^INDEX122' "$p/logs/index-base.log") <(grep '^INDEX122' "$p/logs/index-$m.log")
done
for r in 0 1 2; do
 for m in base direct slab; do
  GOMAXPROCS=1 GOGC=100 taskset -c 8 "$p/index_$m.test" -test.run '^$' -test.bench '^BenchmarkMA122IndexFinish$' -test.benchmem -test.benchtime=100ms > "$p/logs/index-bench-$r-$m.log"
 done
done
