#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); scratch=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$scratch"/{raw,variants,patches}
git -C "$repo" show "$pin:zeros3.go" > "$scratch/base.go"
python3 "$here/candidates.py" "$scratch/base.go" "$scratch/patches"
for tag in base batchcopies indexstream localitymaps rankpermutation windowlogical windowreuse stack; do
  if [[ ${MA16_RESUME_PRIMARY:-0} == 1 && "$tag" != base && "$tag" != localitymaps && -x "$scratch/$tag.test" ]] &&
     grep -q '^PASS$' "$scratch/raw/$tag.check"; then continue; fi
  w="$scratch/variants/$tag"
  mkdir -p "$w"; cp "$scratch/base.go" "$w/zeros3.go"; cp "$here/ma16_test.go" "$w/"
  (
    cd "$w"
    if [[ "$tag" == stack ]]; then
      for p in "$scratch"/patches/{batchcopies,indexstream,localitymaps,rankpermutation,windowlogical,windowreuse}.patch; do git apply --check "$p"; git apply "$p"; done
    elif [[ "$tag" != base ]]; then
      p="$scratch/patches/$tag.patch"; git apply --check "$p"; git apply "$p"
    fi
    "$go" test -c -o "$scratch/$tag.test" zeros3.go ma16_test.go
    "$scratch/$tag.test" -test.run '^TestMA16' -test.v
  ) > "$scratch/raw/$tag.check" 2>&1
done
for m in batchcopies:Batches indexstream:Index localitymaps:Compact rankpermutation:Rank windowlogical:Windows windowreuse:Windows; do
  tag=${m%:*}; group=${m#*:}; dst="$scratch/raw/$tag.bench"
  if [[ ${MA16_RESUME_PRIMARY:-0} == 1 && -f "$dst" ]] && [[ $(grep -c '^PASS$' "$dst") == 10 ]]; then continue; fi
  : > "$dst"
  for i in {1..5}; do
    order=(base "$tag"); if (( i % 2 == 0 )); then order=("$tag" base); fi
    for side in "${order[@]}"; do
      {
        printf 'TRIAL %d %s\n' "$i" "$side"
        "$scratch/$side.test" -test.run '^$' -test.bench "^BenchmarkMA16$group$" -test.benchtime=85ms -test.benchmem
      } >> "$dst" 2>&1
    done
  done
done
python3 "$here/summarize.py" "$scratch/raw"
