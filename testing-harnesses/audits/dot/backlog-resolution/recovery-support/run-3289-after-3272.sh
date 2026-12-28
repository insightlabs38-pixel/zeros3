#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3272/out/qualification.exit)" = 0
test "$(cat studies/3272/out/external.exit)" = 0
test "$(cat studies/3278/out/qualification.exit)" = 0
test "$(cat studies/3278/out/external.exit)" = 0
test "$(cat studies/3282/out/qualification.exit)" = 0
test "$(cat studies/3282/out/external.exit)" = 0
base=/tmp/zs-base235/zeros3.go;test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-columnrename3289.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3265/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3272/out/candidate.patch)
blob=$(cat studies/3272/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3289/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3289 '^TestBacklogNativeParquet(ColumnRenameMetadata3289|PandasRangeProjection3272)$' producer_guard235_test.go owner_helpers1467_test.go studies/3289/out
set +e
python -P studies/3289/external-check.py /workspace/scratch/59970b1bf780 > studies/3289/out/external.json 2> studies/3289/out/external.stderr;rc=$?
python -P studies/3272/external-check.py /workspace/scratch/59970b1bf780 > studies/3289/out/row-regression-external.json 2> studies/3289/out/row-regression-external.stderr;rc2=$?
set -e;echo "$rc" > studies/3289/out/external.exit;echo "$rc2" > studies/3289/out/row-regression-external.exit
test "$rc" = 0 && test "$rc2" = 0
