#!/usr/bin/env bash
set -euo pipefail
p="$d/lr74/tmp"
for _ in $(seq 1 300); do
 if grep -qs '^PASS$' "$p/logs/race.log" && grep -qs '^PASS$' "$p/logs/guard.log"; then break; fi
 sleep 1
done
test -x "$p/lr74-v4.test"
export LR74_INPUTS="$d/lr50/tmp/archives/libarchive-3.8.1.tar.gz:$d/lr52/tmp/assets/nyc-green-2025-01.parquet:$d/lr52/tmp/assets/pa_brotli_q11.parquet:$p/papers/f3.pdf"
export GOMAXPROCS=1 GOGC=100 LR74_COHORT=quiet
seq=(stock cover16 sample-predict stock stock stock cover16 stock stock sample-predict)
for i in "${!seq[@]}"; do
  m=${seq[$i]}
  LR74_MODES="$m" taskset -c 8 "$p/lr74-v4.test" -test.v -test.run '^TestLR74Screen$' > "$p/logs/quiet-$i-$m.log"
  grep -q '^PASS$' "$p/logs/quiet-$i-$m.log"
done
