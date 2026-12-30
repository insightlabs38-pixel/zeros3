#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4041/out/qualification.exit || exit 0
test "$(cat studies/4005/out/qualification.exit)" = 0
test "$(cat studies/4025/out/compare.exit)" = 0
test "$(cat studies/4045/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4041.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir -p "$w/input/legacy" "$w/input/latest"
jar="$base/zs-orc-java4025/orc-tools-2.1.3-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.1.3-uber.jar";python studies/4025/acquire.py "$jar" >"$w/vendor.json";cmp studies/4025/out/vendor.json "$w/vendor.json";fi
python studies/4041/witness.py "$w/input/legacy" "$jar" >"$w/witness.json";cmp studies/4041/out/witness.json "$w/witness.json"
latest="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$latest";then latest="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$latest" >"$w/latest-vendor.json";cmp studies/4045/out/vendor.json "$w/latest-vendor.json";fi
python studies/4046/witness.py "$w/input/latest" "$latest" >"$w/latest-witness.json";cmp studies/4046/out/witness.json "$w/latest-witness.json"
export ZS4041_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch)
blob=24fd4a6c6b52c78b9c5887c97f229acf5028bf76
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4041/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4041/native.patch)" = f32847e72fbf66feba78bd8ff1490d08b4471d2b
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4041 '^TestBacklogNativeORCCalendar4041$' producer_guard235_test.go owner_helpers1467_test.go studies/4041/out
