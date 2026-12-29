#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3597/out/qualification.exit;then exit 0;fi
for n in 3560 3576 3591;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
bash recovery-support/restore-nix-cache3550.sh
if ! test -d "$base/zs-nar3543/xz3559";then python studies/3559/producer.py "$base" >"$base/zs-nar3543/reproduced3559.json";cmp studies/3559/out/result.json "$base/zs-nar3543/reproduced3559.json";fi
python studies/3576/producer.py "$base" >"$base/zs-nar3543/reproduced3576.json";cmp studies/3576/out/producers.json "$base/zs-nar3543/reproduced3576.json"
python studies/3597/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3597 '^TestBacklogNativeCheckedXZStream3597$' producer_guard235_test.go owner_helpers1467_test.go studies/3597/out
