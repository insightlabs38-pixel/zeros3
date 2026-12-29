#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3573/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-nix-cache3550.sh
if ! test -f "$base/zs-nar3543/zst3551/concat.zst";then python studies/3551/producer.py "$base" >"$base/zs-nar3543/reproduced3551.json";cmp studies/3551/out/result.json "$base/zs-nar3543/reproduced3551.json";fi
python studies/3573/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3573 '^TestBacklogNativeZstdDecoder3573$' producer_guard235_test.go owner_helpers1467_test.go studies/3573/out
