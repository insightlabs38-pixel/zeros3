#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3936/out/qualification.exit || exit 0
test "$(cat studies/3924/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/alias3936.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3924/out/candidate.patch)
blob=2a177259a2e059de98ef62be28b24dca90efeef1;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3936/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3936/native.patch)" = 762036c1d1924beb40556e56d4e9d7340beaa426
cmp studies/3936/stock_oracle_test.go studies/3924/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3936 '^TestBacklogNative(TreeAliasCLI3936|AliasHistory3924)$' producer_guard235_test.go owner_helpers1467_test.go studies/3936/out
