#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
for n in 3102 3098 3100;do if test "$n" = 3102;then test "$(cat studies/$n/out/qualification.exit)" = 0;else test "$(cat studies/$n/out/exit)" = 0;fi;done
base=/workspace/scratch/59970b1bf780/zs-3078-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/3078/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-3102-src;mkdir -p "$src";if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3102/out/candidate.patch);fi
blob=$(cat studies/3102/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3101/native.patch;then python studies/3101/materialize.py "$src/zeros3.go" studies/3101/engine.tmp.go;gofmt -w studies/3101/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3101/engine.tmp.go >studies/3101/native.patch || test "$?" = 1;rm studies/3101/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3101 '^TestBacklog(NativeTIFFFloat3101|NativeTIFFDecodedBlocks3089|NativeTIFFLayout3078|NativeTIFFPhysical3069)$' producer_guard235_test.go owner_helpers1467_test.go studies/3101/out >studies/3101/out-launch.txt 2>&1
