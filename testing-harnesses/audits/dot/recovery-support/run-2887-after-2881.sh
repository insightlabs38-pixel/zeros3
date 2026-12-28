#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2881/out/qualification.exit)" = 0
src=/workspace/scratch/59970b1bf780/zs-2881-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go"; then
 cp /tmp/zs-base235/zeros3.go "$src/zeros3.go"
 (cd "$src" && patch -p1 </tmp/zs-resume/studies/2881/out/candidate.patch)
fi
blob=$(cat studies/2881/out/final-engine.txt)
test "$(git hash-object "$src/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$src/zeros3.go" "$blob" studies/2887 '^TestBacklogOrdinaryGzipFamilyEconomics2887$' owner_helpers1467_test.go studies/2887/out >studies/2887/out-launch.txt 2>&1
