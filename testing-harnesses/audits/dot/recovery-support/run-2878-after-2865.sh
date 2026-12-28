#!/bin/bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(cat studies/2865/out/qualification.exit)" == 0 ]]
base=/tmp/zs-base2865;mkdir -p "$base"
if [[ ! -f "$base/zeros3.go" ]];then cp /tmp/zs-base235/zeros3.go "$base/zeros3.go";(cd "$base";patch --fuzz=0 -p1 </tmp/zs-resume/studies/2865/out/candidate.patch);fi
blob="$(cat studies/2865/out/final-engine.txt)"
[[ "$(git hash-object "$base/zeros3.go")" == "$blob" ]]
bash recovery-support/qualify-reference.single-20261226T1617.sh "$base/zeros3.go" "$blob" studies/2878 '^TestBacklogNativeRootShapeCharge2865$' owner_helpers1467_test.go studies/2878/out >studies/2878/out-launch.txt 2>&1
