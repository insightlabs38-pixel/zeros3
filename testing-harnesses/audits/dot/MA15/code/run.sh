#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); scratch=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p "$scratch"/{raw,variants,patches}
git -C "$repo" show "$pin:zeros3.go" > "$scratch/base.go"
python3 "$here/candidates.py" "$scratch/base.go" "$scratch/patches"
for tag in base digestgrowth naturalorder drypaths partrefs verifyhealthy subjects stack; do
  w="$scratch/variants/$tag"
  mkdir -p "$w"; cp "$scratch/base.go" "$w/zeros3.go"; cp "$here/ma15_test.go" "$w/"
  (
    cd "$w"
    if [[ "$tag" == stack ]]; then
      for patch in "$scratch"/patches/{digestgrowth,drypaths,naturalorder,partrefs,subjects,verifyhealthy}.patch; do git apply --check "$patch"; git apply "$patch"; done
    elif [[ "$tag" != base ]]; then
      patch="$scratch/patches/$tag.patch"; git apply --check "$patch"; git apply "$patch"
    fi
    "$go" test -c -o "$scratch/$tag.test" zeros3.go ma15_test.go
    "$scratch/$tag.test" -test.run '^TestMA15' -test.v
  ) > "$scratch/raw/$tag.check" 2>&1
done
for m in digestgrowth:Digest naturalorder:Chunks drypaths:DryRun partrefs:Parts verifyhealthy:Healthy subjects:Subjects; do
  tag=${m%:*}; pattern=${m#*:}; output="$scratch/raw/$tag.bench"; : > "$output"
  for i in {1..5}; do
    order=(base "$tag"); if (( i % 2 == 0 )); then order=("$tag" base); fi
    for side in "${order[@]}"; do
      {
        printf 'TRIAL %d %s\n' "$i" "$side"
        "$scratch/$side.test" -test.run '^$' -test.bench "^BenchmarkMA15$pattern$" -test.benchtime=90ms -test.benchmem
      } >> "$output" 2>&1
    done
  done
done
python3 "$here/summarize.py" "$scratch/raw"
