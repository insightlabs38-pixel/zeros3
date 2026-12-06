#!/usr/bin/env bash
set -euo pipefail
p="$d/ma123/tmp"
for _ in $(seq 1 280); do
 if grep -qs '^PASS$' "$p/logs/race.log" && test -x "$p/standalone"; then break; fi
 sleep 1
done
export GOMAXPROCS=4 GOGC=100
seq=(base cover_retain_ratio cover_retain_ratio base base cover_retain_ratio cover_retain base cover_retain_ratio cover_retain)
for i in "${!seq[@]}"; do
 m=${seq[$i]}; b="$p/physical-$m.test"
 taskset -c 5-8 "$b" -test.run '^TestMA123Packed$' -test.v > "$p/logs/quiet-pack-$i-$m.log"
 taskset -c 5-8 "$b" -test.run '^$' -test.bench '^BenchmarkMA123(Windows|ColdWindows)$' -test.benchmem -test.benchtime=100ms > "$p/logs/quiet-bench-$i-$m.log"
done
