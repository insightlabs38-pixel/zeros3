#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3923/out/qualification.exit || exit 0
test "$(cat studies/3903/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/cache3923.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3903/out/candidate.patch)
blob=7fdabaeac47ec8338754da81c4ca2636a8fb8e6f;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir "$w/arrow" "$w/sql"
python studies/3909/producer.py "$w/arrow" >"$w/arrow.json";cmp studies/3909/out/producer.json "$w/arrow.json"
python studies/3919/experiment.py "$w/sql" >"$w/sql.json";cmp studies/3919/out/result.json "$w/sql.json"
export ZS3923_ARROW="$w/arrow" ZS3923_SQL="$w/sql"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3923 '^TestBacklogScopedNativeProofCache3923$' owner_helpers1467_test.go studies/3923/out
test -z "$(ls -A "$w/arrow")";test -z "$(ls -A "$w/sql")"
