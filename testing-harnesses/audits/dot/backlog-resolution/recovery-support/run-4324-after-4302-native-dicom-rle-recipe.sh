#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4324/out/qualification.exit || exit 0
test "$(cat studies/4302/out/qualification.exit)" = 0
test "$(cat studies/4324/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/rle4324.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4296_INPUT="$base/zs-dicom4296" ZS4301_INPUT="$w/derived"
python studies/4296/acquire.py "$ZS4296_INPUT" > "$w/dicom.sha";cmp studies/4296/out/wheel.sha "$w/dicom.sha"
export PYTHONPATH="$ZS4296_INPUT/vendor:$base/zs-array2093-vendor"
python studies/4301/producer.py "$ZS4301_INPUT" > "$w/derived.json";cmp studies/4301/out/result.json "$w/derived.json"
python studies/4323/reference.py "$ZS4296_INPUT" "$ZS4301_INPUT" studies/4300/out/result.json "$w/derived.json" > "$w/ref.json";cmp studies/4323/out/result.json "$w/ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4302/out/candidate.patch)
blob=$(cat studies/4302/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4324/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4324 '^TestBacklogNativeDICOMRLERecipe4324$' producer_guard235_test.go owner_helpers1467_test.go studies/4324/out
