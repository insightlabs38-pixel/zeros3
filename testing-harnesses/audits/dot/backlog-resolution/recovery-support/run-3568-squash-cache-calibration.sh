#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3568/out/qualification.exit;then exit 0;fi
for n in 3539 3516;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
bash recovery-support/restore-squashfs3511.sh
w=$(mktemp -d "$TMPDIR/squash-calibration.XXXXXX");trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 3539 3516;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done)>/dev/null;blob=$(cat studies/3516/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3568 '^TestBacklogNativeSquashCacheCalibration3568$' owner_helpers1467_test.go studies/3568/out
