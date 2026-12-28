#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/3069/out/qualification.exit)" = 0
test "$(cat studies/3077/out/exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-3069-src
mkdir -p "$src";if ! test -s "$src/zeros3.go";then cp /tmp/zs-base235/zeros3.go "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3069/out/candidate.patch);fi
blob=$(cat studies/3069/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/3078/native.patch;then python studies/3078/materialize.py "$src/zeros3.go" studies/3078/engine.tmp.go;gofmt -w studies/3078/engine.tmp.go;diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/3078/engine.tmp.go >studies/3078/native.patch || test "$?" = 1;rm studies/3078/engine.tmp.go;fi
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$src/zeros3.go" "$blob" studies/3078 '^TestBacklog(NativeTIFFLayout3078|NativeTIFFPhysical3069)$' producer_guard235_test.go owner_helpers1467_test.go studies/3078/out >studies/3078/out-launch.txt 2>&1
