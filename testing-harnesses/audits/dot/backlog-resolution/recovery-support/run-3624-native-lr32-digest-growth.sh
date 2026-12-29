#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3624/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-nar3543.sh
python studies/3624/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3624 '^TestBacklogNative(DigestGrowth3624|LR32Occupancy3623)$' producer_guard235_test.go owner_helpers1467_test.go studies/3624/out
