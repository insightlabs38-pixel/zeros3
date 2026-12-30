#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4044_SOURCE="$base/zs-dot.xdz0Ui/toolchain/go/src"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4044/out/qualification.exit || exit 0
test "$(cat studies/4034/out/qualification.exit)" = 0
test "$(cat studies/4043/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proj4044.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4044/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4044/native.patch)" = b7f447b960546422c1396d8acd97afbcb51ac386
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4044 '^TestBacklogNativeSparseProjectionBuild4044$' producer_guard235_test.go owner_helpers1467_test.go studies/4044/out
