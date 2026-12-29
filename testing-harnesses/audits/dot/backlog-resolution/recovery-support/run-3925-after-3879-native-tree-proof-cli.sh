#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3925/out/qualification.exit || exit 0
test "$(cat studies/3879/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/tree3925.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch)
blob=39f23b51f7dbc387ef96eb8d8e50bbbd5c91baf7;test "$(git hash-object "$w/zeros3.go")" = "$blob"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
python studies/3925/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3925/native.patch)" = a1fefa190819590f8253af8621c23712cbd69b81
cmp studies/3925/stock_oracle_test.go studies/3879/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3925 '^TestBacklogNative(TreeProofCLI3925|ExplicitRangeProof3879)$' producer_guard235_test.go owner_helpers1467_test.go studies/3925/out
