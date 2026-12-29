#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3938/out/qualification.exit || exit 0
test "$(cat studies/3905/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/path3938.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3899/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3905/out/candidate.patch)
blob=fc732b76ef01dce708f8a871b4345e721e15c6bb;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3938/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3938/native.patch)" = afb7786c8b7407c365cf4ca4b0c983e39514490f
cmp studies/3938/stock_oracle_test.go studies/3899/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3938 '^TestBacklogNative(TreePathCLI3938|PathHistoryAPI3899)$' producer_guard235_test.go owner_helpers1467_test.go studies/3938/out
