#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MA69_FIXTURES="$PWD/tmp/fixtures" GOMAXPROCS=${GOMAXPROCS:-2}
left=${1:-stock}
right=${2:-combined}
bench=${3:-'^BenchmarkMA69'}
cpu=()
[[ -z "${MA69_CPUS:-}" ]] || cpu=(taskset -c "$MA69_CPUS")
for i in 1 2 3 4 5; do
 a=("$left" "$right"); [[ $((i%2)) == 1 ]] || a=("$right" "$left")
 for k in "${a[@]}"; do
   "${cpu[@]}" "tmp/$k/engine.test" -test.run '^$' -test.bench "$bench" -test.benchtime=90ms >"raw/pair-$left-$right-$i-$k.txt"
 done
done
