#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2904/out/qualification.exit)" = 0
prior=/workspace/scratch/59970b1bf780/zs-2903-src
test "$(git hash-object "$prior/zeros3.go")" = "$(cat studies/2903/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2904-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then
 cp "$prior/zeros3.go" "$src/zeros3.go"
 patch --fuzz=0 -p1 -d "$src" -i /tmp/zs-resume/studies/2904/out/candidate.patch
fi
blob=$(cat studies/2904/out/final-engine.txt)
test "$(git hash-object "$src/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$src/zeros3.go" "$blob" studies/2907 '^TestBacklogNativeCRAMReplayCost2907$' owner_helpers1467_test.go studies/2907/out >studies/2907/out-launch.txt 2>&1
