#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?path to a checkout containing DF39 (read-only)}")
mode=${2:-check}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw patches
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
echo '4c796ba796b25b23ec94b718ef19056a8059a193cf4720fa11c8abc0c813737d  base/zeros3.go' | sha256sum -c
if [[ "$mode" = patch ]]; then
  tools/build.sh gzip range directory raw cache combined storebuild stream batch ring clippedring deep
  exit
fi
export ROOT_TESTS="$PWD/tmp/pinned-tests"
mkdir -p "$ROOT_TESTS"
git -C "$repo" archive "$pin" | tar -x -C "$ROOT_TESTS" --wildcards 'zeros3_*test.go' 'go.mod'
export GOFLAGS=${GOFLAGS:--p=1}
export GOGC=${GOGC:-56}
export GOMAXPROCS=${GOMAXPROCS:-4}
for k in stock deep combined clippedring; do
  tools/build.sh "$k" >"raw/build-$k-final.txt" 2>&1
  opts=(); [[ "$k" = stock ]] || opts=(MA67_TIGHT_GZIP=1 MA67_TIGHT_RANGE=1)
  env "${opts[@]}" "tmp/$k/engine.test" -test.v -test.run '^Test(MA67|B8(CanonicalCrossFormat|ZipExact|ZipTableFuzz|ConcurrentReads)|DF30CanonCache$)' >"raw/test-$k-final.txt" 2>&1
done
if [[ "$mode" = bench ]]; then
  env -u GOGC tools/matrix.sh stock deep
  env -u GOGC tools/matrix.sh combined clippedring
  python3 tools/summarize.py raw
fi
