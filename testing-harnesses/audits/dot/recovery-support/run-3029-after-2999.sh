#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2999/out/qualification.exit)" = 0
base=/workspace/scratch/59970b1bf780/zs-2975-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2975/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2999-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2999/out/candidate.patch);fi
blob=$(cat studies/2999/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3029/native.patch;then cat "$src/zeros3.go" studies/3029/typed.go.txt >studies/3029/engine.tmp.go;gofmt -w studies/3029/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3029/engine.tmp.go >studies/3029/native.patch || test "$?" = 1;rm studies/3029/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3029 '^TestBacklog(NativeTileDBSparseTypedBounds3029|NativeTileDBSparseBounds2999|TileDBNativeSchema2975|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/3029/out >studies/3029/out-launch.txt 2>&1
