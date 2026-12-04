#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
w="$scratch/variants/indexfit";mkdir -p "$w";cp "$scratch/base.go" "$w/zeros3.go";cp "$here/ma16_test.go" "$w/"
python3 "$here/index_fit.py" "$scratch/base.go" "$scratch/variants/indexstream/zeros3.go" "$scratch/alternatives/indexfit.patch"
(
 cd "$w"; p="$scratch/alternatives/indexfit.patch"; git apply --check "$p"; git apply "$p"
 "$go" test -c -o "$scratch/indexfit.test" zeros3.go ma16_test.go
 "$scratch/indexfit.test" -test.v -test.run '^TestMA16'
) > "$scratch/raw/indexfit.check" 2>&1
out="$scratch/raw/indexfit.bench"; : > "$out"
for i in {1..5};do
 order=(base indexfit); if (( i % 2 == 0 )); then order=(indexfit base);fi
 for side in "${order[@]}";do
  {
   printf 'TRIAL %d %s\n' "$i" "$side"
   "$scratch/$side.test" -test.run '^$' -test.bench '^BenchmarkMA16Index$' -test.benchmem -test.benchtime=100ms
  } >> "$out" 2>&1
 done
done
python3 "$here/summarize.py" "$scratch/raw"
