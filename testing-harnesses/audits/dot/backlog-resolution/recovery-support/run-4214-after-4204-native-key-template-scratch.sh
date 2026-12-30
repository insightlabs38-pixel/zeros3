#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4214/out/qualification.exit || exit 0
test "$(cat studies/4204/out/qualification.exit)" = 0
test "$(cat studies/4214/out/preflight.exit)" = 0
bash studies/4141/acquire.sh "$base/zs-fastq4141";bash studies/4144/acquire.sh "$base/zs-fastq4144"
w=$(mktemp -d "$TMPDIR/key-scratch4214.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4204_FIXTURES="$w"
python studies/4204/fixtures.py "$base/zs-fastq4141" "$base/zs-fastq4144" "$w" > "$w/manifest.json";cmp studies/4204/out/fixture-manifest.json "$w/manifest.json"
go build -o "$w/producer" studies/4213/producer.go;export ZS4213_HOLDOUT="$w/holdout.bin"
"$w/producer" /tmp/zs-base235/zeros3.go "$ZS4213_HOLDOUT" > "$w/holdout.json";cmp studies/4213/out/fixture-manifest.json "$w/holdout.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4204/out/candidate.patch)
blob=$(cat studies/4204/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4214/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4214 '^TestBacklogExactKeyTemplateScratch4214$' producer_guard235_test.go owner_helpers1467_test.go studies/4214/out
