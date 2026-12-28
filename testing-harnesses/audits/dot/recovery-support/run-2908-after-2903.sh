#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2903/out/qualification.exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-2903-src
test "$(git hash-object "$src/zeros3.go")" = "$(cat studies/2903/out/final-engine.txt)"
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$(cat studies/2903/out/final-engine.txt)" studies/2908 '^TestBacklogNativeCRAM(BlockView2902|RANSGraph2904|RANSReadModel2908)$' producer_guard235_test.go owner_helpers1467_test.go studies/2908/out >studies/2908/out-launch.txt 2>&1
