#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3937/out/qualification.exit || exit 0
test "$(cat studies/3927/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/cache3937.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3927/out/candidate.patch)
blob=f8b982ace8fabb61c90b213d6b645956d4e53385;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3937/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3937/native.patch)" = b99b798326368b6c7ba39f6545d6ba70bd248e7a
cmp studies/3937/stock_oracle_test.go studies/3927/regression_test.go
mkdir -p "$w/arrow" "$w/sql"
python studies/3909/producer.py "$w/arrow" >"$w/arrow.json";cmp studies/3909/out/producer.json "$w/arrow.json"
python studies/3919/experiment.py "$w/sql" >"$w/sql.json";cmp studies/3919/out/result.json "$w/sql.json"
export ZS3927_ARROW="$w/arrow" ZS3927_SQL="$w/sql"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3937 '^TestBacklogNativeProofCache(NoCopy3937|3927|Ownership3927)$' producer_guard235_test.go owner_helpers1467_test.go studies/3937/out
