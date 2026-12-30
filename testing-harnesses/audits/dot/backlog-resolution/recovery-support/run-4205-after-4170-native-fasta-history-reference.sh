#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4205/out/qualification.exit || exit 0
test "$(cat studies/4170/out/qualification.exit)" = 0
bash studies/4133/acquire.sh "$base/zs-fasta4133";bash studies/4155/acquire.sh "$base/zs-fasta4155"
w=$(mktemp -d "$TMPDIR/fasta4205.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4205_FIXTURES="$w/input";python studies/4205/producer.py "$base/zs-fasta4133" "$base/zs-fasta4155" "$ZS4205_FIXTURES" > "$w/manifest.json";cmp studies/4205/out/fixture-manifest.json "$w/manifest.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4136 4170;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4170/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4205 '^TestBacklogNativeFASTAHistoryGrouping4205$' owner_helpers1467_test.go studies/4205/out
