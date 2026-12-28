#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3181/out/qualification.exit)" = 0
test "$(cat studies/3163/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-alprecipe3183.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3163/out/candidate.patch)
blob=$(cat studies/3163/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3183/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3183 '^TestBacklogNativeParquetALPRepresentation3182$' producer_guard235_test.go owner_helpers1467_test.go studies/3183/out
