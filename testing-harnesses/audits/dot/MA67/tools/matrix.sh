#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
left=${1:-stock}
right=${2:-deep}
export GOMAXPROCS=${GOMAXPROCS:-4}
pin=()
if [[ -n "${MA67_CPUS:-}" ]]; then pin=(taskset -c "$MA67_CPUS"); fi
for i in 1 2 3 4 5; do
  attempts=("$left" "$right")
  [[ $((i % 2)) = 1 ]] || attempts=("$right" "$left")
  for k in "${attempts[@]}"; do
    "${pin[@]}" "tmp/$k/engine.test" -test.run '^$' -test.bench '^BenchmarkMA67ZIP(Read|Build|Directory)$' -test.benchtime=120ms >"raw/pair-${left}-${right}-${i}-${k}.txt" 2>&1
  done
done
