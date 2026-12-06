#!/usr/bin/env bash
set -euo pipefail
p="$d/ma123/tmp"
for _ in $(seq 1 280); do
 if grep -qs '^PASS$' "$p/logs/lazy-race.log" && test -x "$p/lazy-standalone"; then break; fi
 sleep 1
done
grep -qs '^PASS$' "$p/logs/lazy-race.log"
export GOMAXPROCS=4 GOGC=100
seq=(base lazy lazy base base base lazy base)
for i in "${!seq[@]}"; do
 m=${seq[$i]}; b="$p/physical-$m.test"
 taskset -c 5-8 "$b" -test.run '^TestMA123Packed$' -test.v > "$p/logs/final-quiet-pack-$i-$m.log"
 taskset -c 5-8 "$b" -test.run '^$' -test.bench '^BenchmarkMA123(Windows|ColdWindows)$' -test.benchmem -test.benchtime=180ms > "$p/logs/final-quiet-bench-$i-$m.log"
done
