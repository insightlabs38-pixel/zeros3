#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
dest="$scratch/variants/flat"; mkdir -p "$dest"
python3 "$here/refine_uploads.py" "$scratch/base.go" "$scratch/variants/uploadfilter/zeros3.go" "$scratch/alternatives/flat.patch" "${MA14_HEAP_MIN:-512}"
cp "$scratch/base.go" "$dest/zeros3.go"
(cd "$dest"; git apply --check "$scratch/alternatives/flat.patch"; git apply "$scratch/alternatives/flat.patch")
for tag in uploadfilter flat; do
 w="$scratch/variants/$tag"
 cp "$here"/ma14{,_flat}_test.go "$w/"
 (cd "$w"; "$go" test -c -o "$scratch/flat-$tag.test" zeros3.go ma14_test.go ma14_flat_test.go; "$scratch/flat-$tag.test" -test.run '^TestMA14' -test.v) > "$scratch/raw/$tag.flatcheck"
done
output="$scratch/raw/flat.bench"; : > "$output"
for i in {1..5};do
 order=(uploadfilter flat); if (( i % 2 == 0 )); then order=(flat uploadfilter); fi
 for side in "${order[@]}"; do
  label="$side"; if [[ "$label" == uploadfilter ]]; then label=base; fi
  {
   printf 'TRIAL %d %s\n' "$i" "$label"
   "$scratch/flat-$side.test" -test.run '^$' -test.bench '^BenchmarkMA14Flat$' -test.benchmem -test.benchtime=110ms
  } >> "$output" 2>&1
 done
done
python3 "$here/summarize.py" "$scratch/raw"
