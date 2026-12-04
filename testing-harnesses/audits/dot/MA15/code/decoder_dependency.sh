#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); scratch=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
# Existing MA1 experiment. Reuse the actual tested source diff, not a new decoder.
git -C "$repo" show d30ec2953c24752cc45dba899ea825469d2ea7ce:testing-harnesses/audits/dot/MA1/patches/ma1-decode.patch > "$scratch/ma1-exact.patch"
sha256sum "$scratch/ma1-exact.patch" | awk '{print $1}' > "$scratch/raw/ma1-diff-sha.txt"
w="$scratch/variants/part-ma1"; mkdir -p "$w"
cp "$scratch/variants/partrefs/zeros3.go" "$w/zeros3.go"
cp "$here/ma15_test.go" "$w/"
(
  cd "$w"
  git apply --check "$scratch/ma1-exact.patch"; git apply "$scratch/ma1-exact.patch"
  "$go" test -c -o "$scratch/part-ma1.test" zeros3.go ma15_test.go
  "$scratch/part-ma1.test" -test.v -test.run '^TestMA15'
) > "$scratch/raw/ma1-combined.check" 2>&1
out="$scratch/raw/decoder-composed.bench"; : > "$out"
for i in {1..5}; do
 order=(partrefs part-ma1); if (( i % 2 == 0 )); then order=(part-ma1 partrefs); fi
 for side in "${order[@]}"; do
  label=decoder-composed
  if [[ "$side" == partrefs ]]; then label=base; fi
  {
   printf 'TRIAL %d %s\n' "$i" "$label"
   "$scratch/$side.test" -test.run '^$' -test.bench '^BenchmarkMA15Parts$' -test.benchmem -test.benchtime=110ms
  } >> "$out" 2>&1
 done
done
python3 "$here/summarize.py" "$scratch/raw"
