#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
source=/tmp/zs-base235/zeros3.go;blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object "$source")" = "$blob" || exit 2
exec 9>/tmp/native-stage-0329.lock;flock 9
# Historical accepted #516/#517 already resolve basic recheck/reuse. Preserve
# 3293-3295 and 3301 drafts, but do not repeat qualification for same feature.
if ! test -f studies/3289/out/qualification.exit && bash recovery-support/restore-geo-metadata3261.sh && bash recovery-support/restore-pandas3266.sh && bash recovery-support/restore-pandas-rich3274.sh;then
 bash recovery-support/run-3289-after-3272.sh || true
 if test "$(cat studies/3289/out/qualification.exit)" = 0 && ! test -f studies/3289/out/external.exit;then python -P studies/3289/external-check.py "$base" > studies/3289/out/external.json 2> studies/3289/out/external.stderr;echo $? > studies/3289/out/external.exit;fi
fi
if ! test -f studies/3302/out/qualification.exit && bash recovery-support/restore-recall-source-20261228T2220.sh;then bash recovery-support/run-3302-after-2397.sh || true;fi
if ! test -f studies/3303/out/qualification.exit;then
 w=$(mktemp -d /tmp/zs-cut-prior3303.XXXXXX);cp "$source" "$w/zeros3.go"; (cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2415/out/candidate.patch)
 prev=3aee1f3ee9059c3311d40cc3cd4a3b9ea15e27f6
 if test "$(git hash-object "$w/zeros3.go")" = "$prev";then bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$prev" studies/3303 '^TestBacklogPriorNamespaceCut3303$' owner_helpers1467_test.go studies/3303/out || true;fi
 rm -rf "$w"
fi
if test "$(sha256sum "$base/zs-alp-actual3175/airports.csv" | cut -d' ' -f1)" = caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3;then
 if ! test -f studies/3297/out/qualification.exit;then bash recovery-support/qualify-reference.single-20261226T1617.sh "$source" "$blob" studies/3297 '^TestBacklogIncumbentRecoveryPartial3297$' owner_helpers1467_test.go studies/3297/out || true;fi
 if test "$(cat studies/3297/out/qualification.exit)" = 0 && ! test -f studies/3298/out/qualification.exit;then bash recovery-support/qualify-independent-large-holdout-20261228.sh "$source" "$blob" studies/3298 '^TestBacklogNativeRecoveryScopedCheck3298$' producer_guard235_test.go owner_helpers1467_test.go studies/3298/out || true;fi
fi
