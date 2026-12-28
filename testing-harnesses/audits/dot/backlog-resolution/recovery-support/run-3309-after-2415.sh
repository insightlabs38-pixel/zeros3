#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3309/out/qualification.exit;then exit 0;fi
w=$(mktemp -d /tmp/zs-cut3309.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2415/out/candidate.patch)
blob=3aee1f3ee9059c3311d40cc3cd4a3b9ea15e27f6;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3309/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3309 '^(TestBacklogStreamingNamespaceCut3309|TestBacklogNativeAtomicRecoveryNamespace2415)$' producer_guard235_test.go owner_helpers1467_test.go studies/3309/out
