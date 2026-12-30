#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4044_SOURCE="$base/zs-dot.xdz0Ui/toolchain/go/src"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4063/out/qualification.exit || exit 0
test "$(cat studies/4044/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proj4063.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"; (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4044/out/candidate.patch)
blob=177ce425e94c7227553008f800ea03b51e96f1c6
test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4063 '^TestBacklogNativeSparseProjectionBuildHoldout4063$' owner_helpers1467_test.go studies/4063/out
