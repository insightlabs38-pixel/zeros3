#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/tmp/zs-base235/zeros3.go;test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-recalltable3302.XXXXXX);trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2397/out/candidate.patch)
blob=$(cat studies/2397/out/final-engine.txt);test "$blob" = 6a7e04d4f101b1d66bdaedfe1641cbcb28d85a26;test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3302/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3302 '^TestBacklogNativeRecallDigestBinding3302$' producer_guard235_test.go owner_helpers1467_test.go studies/3302/out
