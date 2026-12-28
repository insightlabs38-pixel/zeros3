#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3239/out/qualification.exit)" = 0
test "$(cat studies/3230/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-ipcsem3240.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";for n in 2553 2555 2594 2600 3225 3230;do patch --fuzz=0 -p1 < "/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/3230/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3240/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3240 '^TestBacklogNativeArrowIPC(Compose3225|FileStream3230|SemanticSchemas3240)$' producer_guard235_test.go owner_helpers1467_test.go studies/3240/out
