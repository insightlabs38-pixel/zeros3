#!/usr/bin/env bash
set -euo pipefail
out=${1:?directory with test executables}
export GOMAXPROCS=4
for trial in {1..7}; do
  case $((trial % 4)) in
    1) order=(base span open short);;
    2) order=(short open span base);;
    3) order=(span base short open);;
    0) order=(open short base span);;
  esac
  for variant in "${order[@]}"; do
    echo "# $trial $variant"
    case "$variant" in
      base) bench='^BenchmarkMA3Run$/./.';;
      span|short) bench='^BenchmarkMA3Run$/./^(hit|miss|mixed)$';;
      open) bench='^BenchmarkMA3Run$/./^open$';;
    esac
    "$out/ma3-$variant.test" -test.run '^$' -test.bench "$bench" -test.benchtime=130ms -test.cpu=4
  done
done
