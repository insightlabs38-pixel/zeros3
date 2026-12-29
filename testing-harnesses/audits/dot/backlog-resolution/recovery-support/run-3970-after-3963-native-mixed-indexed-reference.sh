#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3970/out/qualification.exit || exit 0
test "$(cat studies/3963/out/qualification.exit)" = 0
test "$(cat studies/3965/out/qualification.exit)" = 0
test "$(git hash-object studies/3963/out/candidate.patch)" = dc49757ab1bcf7e570ddafcaa5f2a23598236b86
w=$(mktemp -d "$TMPDIR/indexed3970.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3963/out/candidate.patch)
blob=3183bd21de80457a7a6286b562d39f5f4b033bc2;test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3970 '^TestBacklogNativeMixedDirectIndexedInventory3970$' owner_helpers1467_test.go studies/3970/out
