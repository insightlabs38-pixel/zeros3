#!/usr/bin/env bash
set -euo pipefail
root=${1:?directory containing control, ablate, candidate test binaries}
export GOMAXPROCS=4
for trial in {1..7}; do
  case $((trial % 3)) in
    1) order=(control ablate candidate) ;;
    2) order=(candidate control ablate) ;;
    0) order=(ablate candidate control) ;;
  esac
  for lane in "${order[@]}"; do
    printf '# %s %s\n' "$trial" "$lane"
    "$root/ma2-$lane-final.test" -test.run '^$' -test.bench '^BenchmarkMA2Index$' -test.benchtime=250ms -test.cpu=4 -test.count=1
  done
done
