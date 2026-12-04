#!/usr/bin/env bash
set -euo pipefail
bin=${1:?directory containing ma4-VARIANT.test}; out=${2:?output directory}
export GOMAXPROCS=4
mkdir -p "$out"
for lane in stream bind ordinal scrub; do
 case "$lane" in
 stream) pat='^BenchmarkMA4Run$' ;;
 bind) pat='^BenchmarkMA4Bind$' ;;
 ordinal) pat='^BenchmarkMA4Ordinal$' ;;
 scrub) pat='^BenchmarkMA4Scrub$' ;;
 esac
 for i in {1..5}; do
  pair=(base "$lane"); if ((i%2==0)); then pair=("$lane" base); fi
  for ver in "${pair[@]}"; do
   printf 'lane=%s pair=%s version=%s\n' "$lane" "$i" "$ver"
   "$bin/ma4-$ver.test" -test.run='^$' -test.bench="$pat" -test.benchmem -test.benchtime=110ms
  done
 done > "$out/$lane.txt"
done
