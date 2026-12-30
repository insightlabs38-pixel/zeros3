#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4133_INPUT="$base/zs-fasta4133" ZS4155_INPUT="$base/zs-fasta4155"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4154/out/qualification.exit || exit 0
test "$(cat studies/4136/out/qualification.exit)" = 0
test "$(cat studies/4140/out/qualification.exit)" = 0
test "$(cat studies/4154/out/preflight.exit)" = 0
bash studies/4133/acquire.sh "$ZS4133_INPUT"
bash studies/4155/acquire.sh "$ZS4155_INPUT"
w=$(mktemp -d "$TMPDIR/grouped4154.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4136;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4136/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4154/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4154 '^TestBacklogNativeGroupedFASTA4154$' producer_guard235_test.go owner_helpers1467_test.go studies/4154/out
