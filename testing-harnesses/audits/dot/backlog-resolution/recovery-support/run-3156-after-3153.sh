#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
for n in 3153 3131;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
src=/workspace/scratch/59970b1bf780/zs-3153-src;mkdir -p "$src";if ! test -s "$src/zeros3.go";then cp /tmp/zs-base235/zeros3.go "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3153/out/candidate.patch);fi
blob=$(cat studies/3153/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3156/native.patch;then cat "$src/zeros3.go" studies/3156/wkb.go.txt studies/3156/verify.go.txt >studies/3156/engine.tmp.go;gofmt -w studies/3156/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3156/engine.tmp.go >studies/3156/native.patch || test "$?" = 1;rm studies/3156/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3156 '^TestBacklog(NativeParquetVerifiedGeometry3156|NativeFileTreeGeoParquet3124)$' producer_guard235_test.go owner_helpers1467_test.go studies/3156/out >studies/3156/out-launch.txt 2>&1
