#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
mkdir -p "$scratch/variants/directroots"
python3 "$here/roots.py" "$scratch/base.go" "$scratch/patches/directroots.patch"
for side in labeled directroots; do
 w="$scratch/variants/direct-$side"; mkdir -p "$w"; cp "$scratch/base.go" "$w/zeros3.go"; cp "$here"/ma15{,_roots}_test.go "$w/"
 (
 cd "$w"
 git apply --check "$scratch/patches/subjects.patch"; git apply "$scratch/patches/subjects.patch"
 if [[ "$side" == directroots ]]; then git apply --check "$scratch/patches/directroots.patch"; git apply "$scratch/patches/directroots.patch"; fi
 "$go" test -c -o "$scratch/direct-$side.test" zeros3.go ma15_test.go ma15_roots_test.go
 "$scratch/direct-$side.test" -test.run '^TestMA15' -test.v
 ) > "$scratch/raw/$side.directcheck" 2>&1
done
output="$scratch/raw/directroots.bench"; : > "$output"
for i in {1..5};do
 order=(labeled directroots); if (( i % 2 == 0 )); then order=(directroots labeled); fi
 for side in "${order[@]}"; do
  label="$side"; if [[ "$label" == labeled ]]; then label=base; fi
  {
   printf 'TRIAL %d %s\n' "$i" "$label"
   "$scratch/direct-$side.test" -test.run '^$' -test.bench '^BenchmarkMA15Direct$' -test.benchmem -test.benchtime=120ms
  } >> "$output" 2>&1
 done
done
python3 "$here/summarize.py" "$scratch/raw"
