#!/usr/bin/env bash
set -euo pipefail
p="$d/ma122/tmp"; dir="$p/quiet"; mkdir -p "$dir"
for _ in $(seq 1 360); do
  grep -q '^PASS$' "$p/logs/final-race.log" 2>/dev/null && test -x "$p/standalone" && break
  sleep 1
done
test -x "$p/standalone"
export GOMAXPROCS=1 GOGC=100
seq=(base direct direct base base base direct base)
for i in "${!seq[@]}"; do
 m=${seq[$i]}
 taskset -c 8 "$p/index_$m.test" -test.run '^$' -test.bench '^BenchmarkMA122IndexFinish$' -test.benchmem -test.benchtime=100ms > "$dir/index-bench-$i-$m.log"
done
python3 "$p/code/summary122.py" "$dir" index > "$p/logs/quiet-index.tsv"
