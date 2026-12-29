#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3541/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-squashfs3511.sh
if ! test -f "$base/zs-squashfs3511/xz-bcj-a.sqfs";then
 python studies/3518/producer.py "$base" >studies/3541/out/producer-restore.json;cmp studies/3518/out/result.json studies/3541/out/producer-restore.json
fi
python studies/3541/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3541 '^TestBacklogNativeLZMA2Stage3522$' owner_helpers1467_test.go studies/3541/out
