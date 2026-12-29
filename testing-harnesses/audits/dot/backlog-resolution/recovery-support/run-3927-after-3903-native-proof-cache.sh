#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3927/out/qualification.exit || exit 0
test "$(cat studies/3923/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/cache3927.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch)
blob=7fdabaeac47ec8338754da81c4ca2636a8fb8e6f;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3927/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3927/native.patch)" = a7854a2e052db879b243182e3dfeb1a3505087c1
cmp studies/3927/stock_oracle_test.go studies/3923/regression_test.go
# Each test and race pass must see a recreated original source fixture; source retirement happens in the test.
mkdir -p "$w/arrow" "$w/sql"
python studies/3909/producer.py "$w/arrow" >"$w/arrow.json";cmp studies/3909/out/producer.json "$w/arrow.json"
python studies/3919/experiment.py "$w/sql" >"$w/sql.json";cmp studies/3919/out/result.json "$w/sql.json"
export ZS3927_ARROW="$w/arrow" ZS3927_SQL="$w/sql"
# Retain existing reference evidence independently. Candidate test uses distinct fixture paths in each process.
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3927 '^TestBacklogNativeProofCache(3927|Ownership3927)$' producer_guard235_test.go owner_helpers1467_test.go studies/3927/out
