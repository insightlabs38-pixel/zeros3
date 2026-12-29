#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3981/out/qualification.exit || exit 0
test "$(cat studies/3968/out/qualification.exit)" = 0
test "$(git hash-object studies/2459/out/candidate.patch)" = 24957beefc13556ae8137e9ca24df3ac537e7b3e
w=$(mktemp -d "$TMPDIR/anchor3981.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/2459/out/candidate.patch)
blob=63f2fdf7ef3f3a07aaf60540d9e752ac99b3680b;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3981/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3981/native.patch)" = 9550829bd38277f1dbb73a03109d4200dc90bcb6
mkdir "$w/sql";python studies/3932/experiment.py "$w/sql" >"$w/sql.json";cmp studies/3932/out/result.json "$w/sql.json"
export ZS3981_SQLITE="$w/sql"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3981 '^TestBacklogNativePressureDetach3981$' producer_guard235_test.go owner_helpers1467_test.go studies/3981/out
