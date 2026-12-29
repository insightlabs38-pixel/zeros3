#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4016/out/qualification.exit || exit 0
test "$(cat studies/4005/out/qualification.exit)" = 0
test "$(cat studies/4010/out/qualification.exit)" = 0
test "$(cat studies/4009/out/compare.exit)" = 0
test "$(cat studies/4012/out/compare.exit)" = 0
test "$(cat studies/4014/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4016.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4016/witness.py "$w/input" >"$w/witness.json";cmp studies/4016/out/witness.json "$w/witness.json"
export ZS4016_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch)
blob=24fd4a6c6b52c78b9c5887c97f229acf5028bf76
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4016/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4016/native.patch)" = 78b06bfa1d939e404b77fc22bfedf041b4884f9e
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4016 '^TestBacklogNativeORCSourceOnlyCompose4016$' producer_guard235_test.go owner_helpers1467_test.go studies/4016/out
