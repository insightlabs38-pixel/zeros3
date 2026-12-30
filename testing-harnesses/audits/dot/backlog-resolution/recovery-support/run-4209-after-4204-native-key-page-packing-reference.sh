#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4209/out/qualification.exit || exit 0
test "$(cat studies/4204/out/qualification.exit)" = 0
test "$(cat studies/4209/out/preflight.exit)" = 0
bash studies/4141/acquire.sh "$base/zs-fastq4141";bash studies/4144/acquire.sh "$base/zs-fastq4144"
w=$(mktemp -d "$TMPDIR/keypage4209.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4204_FIXTURES="$w"
python studies/4204/fixtures.py "$base/zs-fastq4141" "$base/zs-fastq4144" "$w" > "$w/manifest.json";cmp studies/4204/out/fixture-manifest.json "$w/manifest.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4204/out/candidate.patch)
blob=$(cat studies/4204/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4209 '^TestBacklogNativeExactKeyPagePacking4209$' owner_helpers1467_test.go studies/4209/out
