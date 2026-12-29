#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3510/out/qualification.exit;then exit 0;fi
for n in 3451 3507 3502;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d /tmp/zs-composefs-verified3510.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 3451 3507;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done);blob=$(cat studies/3507/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-composefs3503.sh
d="$base/zs-composefs3503";mkdir -p "$d/metadata-input";cp "$d/original-a.cfs" "$d/holdout-a.cfs" "$d/metadata-input/"
python studies/3510/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3510 '^TestBacklogNativeVerifiedComposeFS3510$' producer_guard235_test.go owner_helpers1467_test.go studies/3510/out
