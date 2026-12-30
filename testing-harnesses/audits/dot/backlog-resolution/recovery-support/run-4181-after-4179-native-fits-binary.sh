#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4178_FIXTURES="$base/zs-fits4178"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4181/out/qualification.exit || exit 0
test "$(cat studies/4179/out/qualification.exit)" = 0
test "$(cat studies/4181/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$ZS4178_FIXTURES"
w=$(mktemp -d "$TMPDIR/fits4181.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4180_FIXTURES="$w"
python studies/4180/produce-q.py "$ZS4178_FIXTURES" "$w/q-derived.fits" > "$w/q-producer.txt";cmp studies/4180/out/q-producer.txt "$w/q-producer.txt"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4179/out/candidate.patch)
blob=$(cat studies/4179/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4181/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4181 '^TestBacklogNativeFITS(Physical4179|Binary4181)$' producer_guard235_test.go owner_helpers1467_test.go studies/4181/out
