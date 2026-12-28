#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2936/out/qualification.exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$src/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
test -s studies/2982/native.patch || bash recovery-support/prepare-2982-after-2936.sh
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$(cat studies/2936/out/final-engine.txt)" studies/2982 '^TestBacklogNativeTileZlib2982$' producer_guard235_test.go owner_helpers1467_test.go studies/2982/out >studies/2982/out-launch.txt 2>&1
