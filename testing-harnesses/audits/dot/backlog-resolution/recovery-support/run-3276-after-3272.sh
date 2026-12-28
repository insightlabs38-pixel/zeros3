#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3272/out/qualification.exit)" = 0
test "$(cat studies/3272/out/external.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-pandasrich3276.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3265/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3272/out/candidate.patch)
blob=$(cat studies/3272/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$work/zeros3.go" "$blob" studies/3276 '^TestBacklogNativeParquetPandasRich3276$' owner_helpers1467_test.go studies/3276/out
set +e;python -P studies/3276/external-check.py /workspace/scratch/59970b1bf780 > studies/3276/out/external.json 2> studies/3276/out/external.stderr;rc=$?;set -e;echo "$rc" > studies/3276/out/external.exit;exit "$rc"
