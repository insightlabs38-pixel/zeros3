#!/usr/bin/env bash
set -euo pipefail
bin=$1; dir=$2; shift 2
export GOMAXPROCS=4
mkdir -p "$dir"
for variant; do
  case "$variant" in
    binary|hex) regex='^BenchmarkMA8Parse$' ;;
    clock) regex='^BenchmarkMA8Clock$' ;;
    frame) regex="^BenchmarkMA8Frame$" ;;
  esac
  for i in {1..5}; do
   versions=(base "$variant"); if ((i%2==0)); then versions=("$variant" base); fi
   for v in "${versions[@]}"; do
    printf 'lane=%s pair=%s version=%s\n' "$variant" "$i" "$v"
    "$bin/ma8-$v.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=95ms
   done
  done > "$dir/$variant.txt"
done
