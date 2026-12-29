#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3928/out/qualification.exit || exit 0
test "$(cat studies/3921/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/meta3928.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3897/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3921/out/candidate.patch)
blob=0af4c879082f9b141b6948eb01facedabff87a7d;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3928/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3928/native.patch)" = 2cdf6001090c97392bf234567ad735855da48b24
cmp studies/3928/stock_oracle_test.go studies/3921/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3928 '^TestBacklogNative(TreeMetadataCLI3928|MetadataProof3921)$' producer_guard235_test.go owner_helpers1467_test.go studies/3928/out
