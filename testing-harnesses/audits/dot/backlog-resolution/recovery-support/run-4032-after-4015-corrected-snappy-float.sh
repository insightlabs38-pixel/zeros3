#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4032/out/qualification.exit || exit 0
test "$(cat studies/4015/out/qualification.exit)" = 0
test "$(cat studies/4018/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4032.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input" "$w/vendor"
python studies/4000/acquire.py "$w/vendor" >"$w/vendor.json";cmp studies/4000/out/vendor.json "$w/vendor.json"
python studies/4007/acquire.py "$w/input" >"$w/java.json";cmp studies/4007/out/vendor.json "$w/java.json"
PYTHONPATH="$w/vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" python studies/4018/experiment.py "$w/input" "$w/input" >"$w/witness.json";cmp studies/4018/out/witness.json "$w/witness.json"
export ZS4019_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4015/out/candidate.patch)
blob=bbde151c7696730e299a2a0187f4cb97ec7c74d9
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4032/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4032/native.patch)" = 0f998bf327418dfb70eac3bb3d42cf368d512ae8
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4032 '^TestBacklogNativeORCFloatGroup4032$' producer_guard235_test.go owner_helpers1467_test.go studies/4032/out
