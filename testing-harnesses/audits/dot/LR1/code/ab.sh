#!/usr/bin/env bash
set -euo pipefail
d=${1:?binary directory}; out=${2:?raw output path}
export GOMAXPROCS=2 ZEROS3_LR_SOURCE="$d/lr-source.go.txt"
: > "$out"
for round in 1 2 3 4 5 6; do
 case $(( round % 3 )) in
  1) order=(base paired grouped);;
  2) order=(paired grouped base);;
  0) order=(grouped base paired);;
 esac
 for lane in "${order[@]}"; do
  printf '# round=%d lane=%s\n' "$round" "$lane" >> "$out"
  (cd "$d/exp"; "$d/lr1-$lane.test" -test.run '^$' -test.bench '^BenchmarkLR1' -test.benchtime 250ms -test.benchmem -test.cpu 2) >> "$out"
 done
done
