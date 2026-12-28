#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
for n in 3048 3023 3028 3035 3040;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
test "$(cat studies/3061/out/oracle.exit)" = 0
base=/workspace/scratch/59970b1bf780/zs-2975-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2975/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-3048-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3048/out/candidate.patch);fi
blob=$(cat studies/3048/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3061/native.patch;then python studies/3061/materialize.py "$src/zeros3.go" studies/3061/engine.tmp.go;gofmt -w studies/3061/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3061/engine.tmp.go >studies/3061/native.patch || test "$?" = 1;rm studies/3061/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3061 '^TestBacklog(NativeTileDBPhysicalFilterPipeline3061|NativeTileDBSparseColumn3014|NativeTileDBSparseColumnContracts3048|NativeTileDBSparseColumnLarge3017|NativeTileDBSparseEmptyVar3048|TileDBNativeSchema2975|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/3061/out >studies/3061/out-launch.txt 2>&1
