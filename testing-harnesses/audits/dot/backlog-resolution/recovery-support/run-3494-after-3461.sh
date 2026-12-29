#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3494/out/qualification.exit;then exit 0;fi
for n in 3451 3459 3461 3462;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
w=$(mktemp -d /tmp/zs-erofs-compressed-projection3494.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 3451 3459 3461;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done);blob=$(cat studies/3461/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-erofs-legacy3456.sh
python studies/3494/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3494 '^TestBacklogNativeEROFSProjection3494$' producer_guard235_test.go owner_helpers1467_test.go studies/3494/out
