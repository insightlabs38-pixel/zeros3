#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3225/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-ipcselect3233.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";for n in 2553 2555 2594 2600 3225;do patch --fuzz=0 -p1 < "/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/3225/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3233/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3233 '^TestBacklogNativeArrowIPC(Compose3225|Selection3233)$' producer_guard235_test.go owner_helpers1467_test.go studies/3233/out
