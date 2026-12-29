#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3580/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-nix-cache3550.sh
python studies/3580/producer.py "$base" >"$base/zs-nar3543/reproduced3580.json";cmp studies/3580/out/producers.json "$base/zs-nar3543/reproduced3580.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3580 '^TestBacklogNativeNixWideClosureTree3580$' owner_helpers1467_test.go studies/3580/out
