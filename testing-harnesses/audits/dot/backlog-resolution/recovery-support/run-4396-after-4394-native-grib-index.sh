#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4396/out/qualification.exit || exit 0
test "$(cat studies/4394/out/qualification.exit)" = 0
test "$(cat studies/4396/out/preflight.exit)" = 0
export ZS4374_INPUT="$base/zs-grib4374"
python studies/4374/acquire.py "$ZS4374_INPUT"
w=$(mktemp -d "$TMPDIR/grib4396.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4393/reference.py "$ZS4374_INPUT" > "$w/metadata.json";cmp studies/4393/out/result.json "$w/metadata.json"
python studies/4395/reference.py > "$w/queries.json";cmp studies/4395/out/result.json "$w/queries.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4377 4394;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4394/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4396/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4396 '^TestBacklogNativeGRIBIndex4396$' producer_guard235_test.go owner_helpers1467_test.go studies/4396/out
