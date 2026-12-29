#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4013/out/qualification.exit || exit 0
test "$(cat studies/4005/out/qualification.exit)" = 0
test "$(cat studies/4007/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4013.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4007/acquire.py "$w/input" >"$w/vendor.json";cmp studies/4007/out/vendor.json "$w/vendor.json"
export ZS4013_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch)
blob=24fd4a6c6b52c78b9c5887c97f229acf5028bf76
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4013/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4013/native.patch)" = dd457d4cfcab3ff066c03d761963e32e2d536c9d
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4013 '^TestBacklogNativeORCJavaSnappy4013$' producer_guard235_test.go owner_helpers1467_test.go studies/4013/out
