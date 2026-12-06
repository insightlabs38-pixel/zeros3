#!/usr/bin/env bash
set -euo pipefail
: "${MA100_MANAGED:?set four representative DEX paths}"
: "${MA105_CPU:=8}"
export GOMAXPROCS=1 GOGC=100
out=$1; shift
mkdir -p "$out"
for round in 1 2 3; do
  if ((round==2)); then
    mapfile -t bins < <(printf '%s\n' "$@" | tac)
  else
    bins=("$@")
  fi
  for bin in "${bins[@]}"; do
    echo "$round $bin"
    taskset -c "$MA105_CPU" "$bin" -test.run='^$' -test.bench='^BenchmarkMA100NativeManaged/decode' -test.benchtime=2x -test.count=1 > "$out/$(basename "$bin").$round.log"
  done
done
