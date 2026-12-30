#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4175/out/qualification.exit || exit 0
test "$(cat studies/4125/out/qualification.exit)" = 0
test "$(cat studies/4175/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/composite4175.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4173_INPUT="$w/input";bash studies/4173/fixtures.sh "$ZS4173_INPUT" > "$w/partition.json";cmp studies/4173/out/partition.json "$w/partition.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4125;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4125/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4175/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4175 '^TestBacklogNativeCompositeFamily4175$' producer_guard235_test.go owner_helpers1467_test.go studies/4175/out
