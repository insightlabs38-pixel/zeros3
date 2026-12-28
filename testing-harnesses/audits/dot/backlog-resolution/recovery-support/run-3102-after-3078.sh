#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
for n in 3070 3078 3081;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
base=/workspace/scratch/59970b1bf780/zs-3069-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/3069/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-3078-src;mkdir -p "$src";if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3078/out/candidate.patch);fi
blob=$(cat studies/3078/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3102/native.patch;then cat "$src/zeros3.go" studies/3102/decode.go.txt >studies/3102/engine.tmp.go;sed -i '/"compress\/gzip"/a\	"compress/zlib"' studies/3102/engine.tmp.go;gofmt -w studies/3102/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3102/engine.tmp.go >studies/3102/native.patch || test "$?" = 1;rm studies/3102/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3102 '^TestBacklog(NativeTIFFDecodedBlocks3089|NativeTIFFLayout3078|NativeTIFFPhysical3069)$' producer_guard235_test.go owner_helpers1467_test.go studies/3102/out >studies/3102/out-launch.txt 2>&1
