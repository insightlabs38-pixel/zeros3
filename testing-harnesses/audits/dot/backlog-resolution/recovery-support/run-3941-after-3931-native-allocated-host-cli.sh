#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3941/out/qualification.exit || exit 0
test "$(cat studies/3931/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/alloc3941.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3931/out/candidate.patch)
blob=b53b005bb53a005a07b61cc8e07e3744b637a722;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3941/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3941/native.patch)" = 6c00e6c99d05e9e9f41f0a3f80fc04bc706167d2
cmp studies/3941/stock_oracle_test.go studies/3931/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3941 '^TestBacklogNative(VolumeAllocatedCLI3941|AllocatedHostImport3931)$' producer_guard235_test.go owner_helpers1467_test.go studies/3941/out
