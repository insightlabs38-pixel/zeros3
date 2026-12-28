#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/3014/out/qualification.exit)" = 0
for n in 2975 2997 3006 3012;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
src=/workspace/scratch/59970b1bf780/zs-2975-src
base=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
if ! test -s "$src/zeros3.go";then mkdir -p "$src";cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2975/out/candidate.patch);fi
blob=$(cat studies/2975/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3048/native.patch;then
 cat "$src/zeros3.go" studies/3048/sparse.go.txt >studies/3048/engine.tmp.go
 gofmt -w studies/3048/engine.tmp.go
 diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3048/engine.tmp.go >studies/3048/native.patch || test "$?" = 1
 rm studies/3048/engine.tmp.go
fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3048 '^TestBacklog(NativeTileDBSparseColumn3014|NativeTileDBSparseColumnContracts3048|NativeTileDBSparseEmptyVar3048|NativeTileDBSparseColumnLarge3017|TileDBNativeSchema2975|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/3048/out >studies/3048/out-launch.txt 2>&1
