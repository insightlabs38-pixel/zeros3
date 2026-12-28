#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
if test -f studies/3272/out/qualification.exit;then
 if test "$(cat studies/3272/out/qualification.exit)" = 0 && ! test -f studies/3272/out/external.exit;then
  set +e;python -P studies/3272/external-check.py /workspace/scratch/59970b1bf780 > studies/3272/out/external.json 2> studies/3272/out/external.stderr;rc=$?;set -e;echo "$rc" > studies/3272/out/external.exit
 fi
 exit 0
fi
test "$(cat studies/3265/out/qualification.exit)" = 0
test "$(cat studies/3265/out/external.exit)" = 0
test "$(cat studies/3271/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-pandas3272.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3265/out/candidate.patch)
blob=$(cat studies/3265/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3272/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3272 '^TestBacklogNativeParquetPandasRangeProjection3272$' producer_guard235_test.go owner_helpers1467_test.go studies/3272/out
set +e
python -P studies/3272/external-check.py /workspace/scratch/59970b1bf780 > studies/3272/out/external.json 2> studies/3272/out/external.stderr
rc=$?;set -e;echo "$rc" > studies/3272/out/external.exit;exit "$rc"
