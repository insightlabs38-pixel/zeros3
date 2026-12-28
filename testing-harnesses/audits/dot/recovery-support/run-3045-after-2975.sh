#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2975/out/qualification.exit)" = 0
for n in 3041 3042 3043;do test "$(cat studies/$n/out/exit)" = 0;done
src=/workspace/scratch/59970b1bf780/zs-2975-src
base=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
if ! test -s "$src/zeros3.go";then mkdir -p "$src";cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2975/out/candidate.patch);fi
blob=$(cat studies/2975/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3045/native.patch;then cat "$src/zeros3.go" studies/3045/stats.go.txt >studies/3045/engine.tmp.go;gofmt -w studies/3045/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3045/engine.tmp.go >studies/3045/native.patch || test "$?" = 1;rm studies/3045/engine.tmp.go;fi
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$blob" studies/3045 '^TestBacklog(NativeTileDBPhysicalStats3045|TileDBNativeSchema2975|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/3045/out >studies/3045/out-launch.txt 2>&1
