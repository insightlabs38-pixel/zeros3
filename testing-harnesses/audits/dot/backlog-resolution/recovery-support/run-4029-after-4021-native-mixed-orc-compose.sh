#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4029/out/qualification.exit || exit 0
test "$(cat studies/4021/out/qualification.exit)" = 0
test "$(cat studies/4023/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4029.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4024/witness.py "$w/input" >"$w/witness.json";cmp studies/4024/out/witness.json "$w/witness.json"
export ZS4024_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4021/out/candidate.patch)
blob=661b668dd41c2c1220fa9ad00e21c58a2bcaa27f
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4029/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4029/native.patch)" = ba7fc0f2e52d9f660d050c865951ccf6f67e6ee2
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4029 '^TestBacklogNativeORCSourceOnlyCompose4029$' producer_guard235_test.go owner_helpers1467_test.go studies/4029/out
