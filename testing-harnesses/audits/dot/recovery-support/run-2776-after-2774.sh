#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
if test "$(cat studies/2774/out/qualification.exit 2>/dev/null || true)" != 0;then echo 'Parent qualification not successful; preserve, do not run supplemental.';exit 0;fi
srcdir=/workspace/scratch/59970b1bf780/zs-2774-exact-final
if ! test -s "$srcdir/zeros3.go";then
 mkdir -p "$srcdir";cp /tmp/zs-base235/zeros3.go "$srcdir/zeros3.go"
 patch --fuzz=0 -p1 -d "$srcdir" -i /tmp/zs-resume/studies/2774/out/candidate.patch
fi
blob="$(cat studies/2774/out/final-engine.txt)"
test "$(git hash-object "$srcdir/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$srcdir/zeros3.go" "$blob" studies/2776 '^TestBacklogCheckpointDemandCancellation2776$' owner_helpers1467_test.go studies/2776/out
