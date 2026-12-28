#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2982/out/qualification.exit)" = 0
base=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2982-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2982/out/candidate.patch);fi
blob=$(cat studies/2982/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$src/zeros3.go" "$blob" studies/3030 '^TestBacklogNativeTileZlibParentABBA3030$' owner_helpers1467_test.go studies/3030/out >studies/3030/out-launch.txt 2>&1
