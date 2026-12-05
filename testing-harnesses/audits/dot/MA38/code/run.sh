#!/usr/bin/env bash
# bash run.sh /path/to/repo /scratch/new-directory
set -euo pipefail
repo=$(realpath "${1:?path to the ZeroS3 git repo}")
scratch=$(realpath -m "${2:?empty scratch directory}")
unit=$(cd "$(dirname "$0")/.." && pwd)
pin=7a97e801e273c9a56317590a25b14cfd5549bb70
mkdir -p "$scratch"
if [[ -n "$(ls -A "$scratch")" ]]; then echo "Use an empty scratch directory" >&2; exit 2; fi
cd "$scratch"
mkdir -p {fixtures,tmp,raw,results}
export TMPDIR="$scratch/tmp" GOMAXPROCS=3 MA38_FIXTURE="$scratch/fixtures/zstd-1.5.7.tar.gz"
curl --fail --location --silent --show-error --max-time 120 https://github.com/meta/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz -o "$MA38_FIXTURE"
printf '%s  %s\n' eb33e51f49a15e023950cd7825ca74a4a2b43db8354825ac24fc1b7ee09e6fa3 "$MA38_FIXTURE" | sha256sum -c -
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$pin" | grep -E '^zeros3.*\.go$')
for variant in stock direct jsoncap timebuf publish-control publish; do
  mkdir -p "source/$variant"
  git -C "$repo" archive "$pin" -- go.mod "${files[@]}" testdata/fb09 | tar -xf - -C "source/$variant"
  source="source/$variant"
  printf '%s  %s\n' 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9 "$source/zeros3.go" | sha256sum -c -
  if [[ "$variant" != stock && "$variant" != publish-control ]]; then
    (cd "$source" && git apply --check "$unit/patches/$variant.patch" && git apply "$unit/patches/$variant.patch")
  fi
  if [[ "$variant" == publish* ]]; then
    cp "$unit/code/publish_test.go" "$source/ma38_publish_test.go"
  else
    cp "$unit/code/ma8_probe_test.go" "$source/ma8_probe_test.go"
    cp "$unit/code/manifest_test.go" "$source/ma38_manifest_test.go"
  fi
  (cd "$source" && go test -c -o "$scratch/tmp/$variant.test" .)
  (cd "$source" && "$scratch/tmp/$variant.test" -test.run='^(TestMA38.*|TestMA8ServedAgainstCanonical|TestFB09.*)$' -test.v) > "raw/proof-$variant.log"
done
for trial in 1 2 3 4 5; do
  if ((trial%2)); then order=(stock direct jsoncap timebuf publish-control publish)
  else order=(timebuf jsoncap direct stock publish publish-control); fi
  for variant in "${order[@]}"; do
    "$scratch/tmp/$variant.test" -test.run='^$' -test.bench='^BenchmarkMA38' -test.count=1 -test.benchtime=80ms -test.benchmem -test.cpu=3 > "raw/b-$trial-$variant.log"
  done
done
python3 "$unit/code/summarize.py" "$scratch/raw" "$scratch/results"
