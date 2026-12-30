#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4038_SOURCE="$base/zs-dot.xdz0Ui/toolchain/go/src" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4038/out/qualification.exit || exit 0
test "$(cat studies/4037/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/proj4038.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4038/witness.py "$ZS4038_SOURCE" >"$w/witness.json";cmp studies/4038/out/witness.json "$w/witness.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4038 '^TestBacklogNativeProjectionBranchRepresentation4038$' owner_helpers1467_test.go studies/4038/out
