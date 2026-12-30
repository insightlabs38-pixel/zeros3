#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4259/out/qualification.exit || exit 0
test "$(cat studies/4181/out/qualification.exit)" = 0
test "$(cat studies/4259/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitsschema4259.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4178_FIXTURES="$base/zs-fits4178" ZS4180_FIXTURES="$w/q" ZS4252_INPUT="$base/zs-fits4252" ZS4258_INPUT="$w/control"
mkdir -p "$ZS4180_FIXTURES" "$ZS4258_INPUT"
bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/tess.sha256";cmp studies/4252/out/source.sha256 "$w/tess.sha256"
python studies/4180/produce-q.py "$ZS4178_FIXTURES" "$ZS4180_FIXTURES/q-derived.fits" > "$w/q.txt";cmp studies/4180/out/q-producer.txt "$w/q.txt"
python studies/4258/producer.py "$ZS4258_INPUT/schema.fits" > "$w/control.json";cmp studies/4258/out/result.json "$w/control.json"
python studies/4257/reference.py "$ZS4178_FIXTURES" "$ZS4180_FIXTURES" "$ZS4252_INPUT" "$ZS4258_INPUT" > "$w/schema.json";cmp studies/4258/out/schema.json "$w/schema.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4181/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4259/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4259 '^TestBacklogNativeFITSTextSchema4259$' producer_guard235_test.go owner_helpers1467_test.go studies/4259/out
