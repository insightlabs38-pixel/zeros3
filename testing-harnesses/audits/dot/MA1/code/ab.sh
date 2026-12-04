#!/usr/bin/env bash
set -euo pipefail
dir=${1:?binary directory}; out=${2:?raw output file}
export GOMAXPROCS=2
: > "$out"
for variant in path decode; do
 case $variant in
  path) rx='^BenchmarkMA1(Path|CAS)$';;
  decode) rx='^BenchmarkMA1(Decode|Manifest)$';;
 esac
 for i in 1 2 3 4 5 6; do
  order=(base "$variant")
  if (( i % 2 == 0 )); then order=("$variant" base); fi
  for lane in "${order[@]}"; do
   printf '# variant=%s round=%d lane=%s\n' "$variant" "$i" "$lane" >> "$out"
   (cd "$dir/exp"; "$dir/ma1-$lane.test" -test.run '^$' -test.bench "$rx" -test.benchtime 300ms -test.benchmem -test.cpu 2) >> "$out"
  done
 done
done
