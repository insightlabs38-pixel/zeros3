#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4015/out/qualification.exit || exit 0
test "$(cat studies/4005/out/qualification.exit)" = 0
test "$(cat studies/4002/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4015.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input" "$w/vendor"
python studies/3996/experiment.py "$w/input" >"$w/producer.json";cmp studies/3996/out/result.json "$w/producer.json"
python studies/4000/acquire.py "$w/vendor" >"$w/vendor.json";cmp studies/4000/out/vendor.json "$w/vendor.json"
PYTHONPATH="$w/vendor:$PYTHONPATH" python studies/4015/witness.py "$w/input" >"$w/witness.json";cmp studies/4015/out/witness.json "$w/witness.json"
export ZS4015_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch)
blob=24fd4a6c6b52c78b9c5887c97f229acf5028bf76
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4015/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4015/native.patch)" = 02956101a8e702aec48ead9f8a05647b7da955f4
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4015 '^TestBacklogNativeORCFloatGroup4015$' producer_guard235_test.go owner_helpers1467_test.go studies/4015/out
