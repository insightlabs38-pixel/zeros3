#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
mkdir -p "$scratch"/{alternatives,followup,raw}
# Run after run.sh; this scratch directory contains the staged pinned variants.
python3 "$here/refine.py" "$scratch"
for m in cursor-short:Cursor verified-pinned:Verified; do
  tag=${m%:*}; type=${m#*:}
  w="$scratch/followup/$tag"; mkdir -p "$w"; cp "$scratch/base.go" "$w/zeros3.go"
  cp "$here/ma13_test.go" "$w/"
  (
    cd "$w"; p="$scratch/alternatives/$tag.patch"; git apply --check "$p"; git apply "$p"
    "$go" test -c -o "$scratch/$tag.test" zeros3.go ma13_test.go
    "$scratch/$tag.test" -test.run '^TestMA13' -test.v
  ) > "$scratch/raw/$tag.check" 2>&1
  dst="$scratch/raw/$tag.bench"; : > "$dst"
  for i in {1..5}; do
    order=(base "$tag"); if (( i % 2 == 0 )); then order=("$tag" base); fi
    for side in "${order[@]}"; do
      {
        printf 'TRIAL %d %s\n' "$i" "$side"
        "$scratch/$side.test" -test.run '^$' -test.bench "^BenchmarkMA13$type$" -test.benchtime=110ms -test.benchmem
      } >> "$dst" 2>&1
    done
  done
done
python3 "$here/summarize.py" "$scratch/raw"
