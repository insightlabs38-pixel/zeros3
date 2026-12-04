#!/usr/bin/env bash
set -euo pipefail
d=${1:?binary directory}; out=${2:?raw output path}
export GOMAXPROCS=1 ZEROS3_LR_SOURCE="$d/lr-source.go.txt"
prefix=()
if command -v taskset >/dev/null && taskset -c 2 true >/dev/null 2>&1; then prefix=(taskset -c 2); fi
printf '# affinity command: %s\n' "${prefix[*]:-none}" > "$out"
for round in {1..8}; do
 order=(base paired-final)
 if ((round%2==0));then order=(paired-final base);fi
 for lane in "${order[@]}"; do
  printf '# round=%d lane=%s\n' "$round" "$lane" >> "$out"
  (cd "$d/exp"; "${prefix[@]}" "$d/lr1-$lane.test" -test.run '^$' -test.bench '^BenchmarkLR1(Chunker|RepeatIngest)/^(random8m|source8m|zeros8m)$' -test.benchtime 450ms -test.benchmem -test.cpu 1) >> "$out"
 done
done
