#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3894/out/qualification.exit;then exit 0;fi
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
test "$(git hash-object studies/3894/historical1701.go.txt)" = 36e1957540fdcda7f67c5251ffbcb93229b41c8e
python studies/3894/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3894 '^TestBacklogNativeExplicitVolumeProof3894$' producer_guard235_test.go owner_helpers1467_test.go studies/3894/out
