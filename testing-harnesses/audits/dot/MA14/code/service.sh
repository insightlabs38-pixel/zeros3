#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
for tag in base stacked; do
 w="$scratch/variants/$tag"
 cp "$here"/ma14{,_service}_test.go "$w/"
 (cd "$w"; "$go" test -c -o "$scratch/service-$tag.test" zeros3.go ma14_test.go ma14_service_test.go)
done
out="$scratch/raw/service.bench"; : > "$out"
for i in {1..5}; do
 order=(base stacked); if (( i % 2 == 0 )); then order=(stacked base); fi
 for side in "${order[@]}"; do
  label="$side"; if [[ "$label" == stacked ]]; then label=service; fi
  {
   printf 'TRIAL %d %s\n' "$i" "$label"
   "$scratch/service-$side.test" -test.run '^$' -test.bench '^BenchmarkMA14Service$' -test.benchtime=110ms -test.benchmem
  } >> "$out" 2>&1
 done
done
python3 "$here/summarize.py" "$scratch/raw"
