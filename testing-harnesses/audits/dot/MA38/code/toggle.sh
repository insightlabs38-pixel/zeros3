#!/usr/bin/env bash
# Run inside the generated scratch source/publish lane after run.sh.
set -euo pipefail
unit=$(cd "$(dirname "$0")/.." && pwd)
out=$(realpath -m "${1:?path for separate lab output}")
: "${MA38_FIXTURE:?set to the checked zstd-1.5.7.tar.gz}"
mkdir -p "$out"/{bench,results}
git apply --check "$unit/code/publish-toggle-control.patch"
git apply "$unit/code/publish-toggle-control.patch"
export GOMAXPROCS=3
go test -c -o "$out/toggle.test" .
for ref in 0 1; do
  MA38_REENCODE=$ref "$out/toggle.test" -test.v -test.run '^TestMA38PublishIdentity$' > "$out/identity-$ref.log"
done
for trial in 1 2 3 4 5; do
  if ((trial%2)); then order=(1 0); else order=(0 1); fi
  for ref in "${order[@]}"; do
    name=publish
    if [[ $ref == 1 ]]; then name=publish-control; fi
    MA38_REENCODE=$ref "$out/toggle.test" -test.run='^$' -test.bench='^BenchmarkMA38Publish$/^binary-(false|true)$/^meta-(40960|81920)$' -test.benchtime=150ms -test.count=1 -test.benchmem -test.cpu=3 > "$out/bench/b-$trial-$name.log"
  done
done
python3 "$unit/code/summarize.py" "$out/bench" "$out/results"
