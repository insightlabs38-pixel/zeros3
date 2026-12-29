#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3525/out/qualification.exit;then exit 0;fi
for n in 3513 3523;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d /tmp/zs-squashfs-bcj3525.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 3513 3523;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done);blob=$(cat studies/3523/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-squashfs3511.sh
d="$base/zs-squashfs3511";if ! test -f "$d/xz-bcj-a.sqfs";then python studies/3518/producer.py "$base" >studies/3525/out/producer-restore.json;cmp studies/3518/out/result.json studies/3525/out/producer-restore.json;fi
if ! test -f "$d/bcj3524/control-33.xz";then python studies/3524/producer.py "$base" >studies/3525/out/controls-restore.json;cmp studies/3524/out/producer.json studies/3525/out/controls-restore.json;fi
python studies/3525/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3525 '^TestBacklogNativeSquashXZBCJ3525$' producer_guard235_test.go owner_helpers1467_test.go studies/3525/out
