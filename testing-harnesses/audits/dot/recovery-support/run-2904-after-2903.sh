#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2903/out/qualification.exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-2903-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go"; then
 cp /tmp/zs-base235/zeros3.go "$src/zeros3.go"
 patch --fuzz=0 -p1 -d "$src" -i /tmp/zs-resume/studies/2903/out/candidate.patch
fi
blob=$(cat studies/2903/out/final-engine.txt)
test "$(git hash-object "$src/zeros3.go")" = "$blob"
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$blob" studies/2904 '^TestBacklogNativeCRAM(BlockView2902|RANSGraph2904)$' producer_guard235_test.go owner_helpers1467_test.go studies/2904/out >studies/2904/out-launch.txt 2>&1
