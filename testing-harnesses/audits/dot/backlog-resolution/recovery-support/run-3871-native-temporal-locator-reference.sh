#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3871/out/qualification.exit;then exit 0;fi
test "$(cat studies/3870/out/analysis.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
sha256sum -c studies/3870/out/inputs.sha256
if ! test -f "$base/zs-chain3789-a/cut16.sqlite" || ! test -f "$base/zs-temporal3870-a/cut12.sqlite";then bash studies/3870/run.sh;fi
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3871 '^TestBacklogNativeTemporalVolumeLocator3871$' owner_helpers1467_test.go studies/3871/out
