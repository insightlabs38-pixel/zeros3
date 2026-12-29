#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4005/out/qualification.exit || exit 0
test "$(cat studies/3996/out/compare.exit)" = 0
test "$(cat studies/4000/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4005.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/3996/experiment.py "$w/input" >"$w/orc.json";cmp studies/3996/out/result.json "$w/orc.json"
mkdir "$w/mixed" "$w/vendor"
python studies/4000/acquire.py "$w/vendor" >"$w/vendor.json";cmp studies/4000/out/vendor.json "$w/vendor.json"
PYTHONPATH="$w/vendor:$PYTHONPATH" python studies/4000/experiment.py "$w/mixed" >"$w/mixed.json";cmp studies/4000/out/result.json "$w/mixed.json"
export ZS3997_INPUT="$w/input" ZS3997_MIXED="$w/mixed"
test "$(git hash-object studies/4005/native.patch)" = 342c7fb131d9e2b056b6c00ddc9a12a687847080
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4005 '^TestBacklogNativeORCPhysicalDirectory4005$' producer_guard235_test.go owner_helpers1467_test.go studies/4005/out
