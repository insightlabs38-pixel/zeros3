#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4135_INPUT="$base/zs-fasta4133"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4135/out/qualification.exit || exit 0
test "$(cat studies/4129/out/qualification.exit)" = 0
bash studies/4133/acquire.sh "$ZS4135_INPUT"
w=$(mktemp -d "$TMPDIR/shortscale4135.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4129/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4135 '^TestBacklogNativeShortRecordScale4135$' owner_helpers1467_test.go studies/4135/out
