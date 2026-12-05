#!/usr/bin/env bash
# From the isolated frame-lazy scratch source, after all timings are finished.
set -euo pipefail
unit=$(cd "$(dirname "$0")/.." && pwd)
path=$(realpath -m "${1:?path for diagnostic output}")
: "${LR28_FIXTURES:?point at the checked fixtures}"
export GOMAXPROCS=3
mkdir -p "$path"
git apply --check "$unit/code/frame-heap-control.patch"
git apply "$unit/code/frame-heap-control.patch"
cp "$unit/code/frame_heap_test.go" lr28_frame_heap_test.go
go test -c -o "$path/heap.test" .
for i in 1 2 3; do
 for toggle in 1 0; do
   LR28_DISABLE_REUSE=$toggle "$path/heap.test" -test.v -test.run '^TestLR28FrameHeapLifetime$' -test.count=1 > "$path/live-$i-$toggle.log"
 done
done
