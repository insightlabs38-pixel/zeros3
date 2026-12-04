#!/usr/bin/env bash
set -euo pipefail
bin=$1; dir=$2; shift 2
export GOMAXPROCS=4
mkdir -p "$dir"
for v; do
  case "$v" in
    spanfd|spanpool) regex='^BenchmarkMA5Span$' ;;
    copy) regex='^BenchmarkMA5Inflate$' ;;
    locator|into) regex='^BenchmarkMA5Lookup$' ;;
  esac
  for i in {1..5}; do
    pair=(base "$v"); if ((i%2==0)); then pair=("$v" base); fi
    for k in "${pair[@]}"; do
      printf 'lane=%s pair=%s version=%s\n' "$v" "$i" "$k"
      "$bin/ma5-$k.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=110ms
    done
  done > "$dir/$v.txt"
done
