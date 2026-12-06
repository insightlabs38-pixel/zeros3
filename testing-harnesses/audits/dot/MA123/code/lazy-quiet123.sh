#!/usr/bin/env bash
set -euo pipefail
p="$d/ma123/tmp"
for _ in $(seq 1 180); do if grep -qs '^PASS$' "$p/logs/lazy.log"; then break; fi; sleep 1; done
grep -q '^PASS$' "$p/logs/lazy.log"
export GOMAXPROCS=4 GOGC=100
seq=(base lazy lazy base cover_retain_ratio lazy base cover_retain_ratio)
for i in "${!seq[@]}"; do
 m=${seq[$i]}; b="$p/physical-$m.test"
 taskset -c 5-8 "$b" -test.run '^TestMA123Packed$' -test.v > "$p/logs/lazy-quiet-pack-$i-$m.log"
 taskset -c 5-8 "$b" -test.run '^$' -test.bench '^BenchmarkMA123(Windows|ColdWindows)$' -test.benchmem -test.benchtime=140ms > "$p/logs/lazy-quiet-bench-$i-$m.log"
done
