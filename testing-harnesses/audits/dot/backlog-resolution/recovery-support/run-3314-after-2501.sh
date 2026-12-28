#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3314/out/qualification.exit;then exit 0;fi
test "$(cat studies/3311/out/qualification.exit)" = 0
work=$(mktemp -d /tmp/zs-group3314.XXXXXX);trap 'rm -rf "$work"' EXIT
cp /tmp/zs-base235/zeros3.go "$work/zeros3.go"
test "$(git hash-object "$work/zeros3.go")" = 1baf52aba7b0f17a40d9b176629462465becff13
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2437/out-resume-toolchain-20261227T1916/candidate.patch)
test "$(git hash-object "$work/zeros3.go")" = 69c9ac689d7bb5fa1e893352c2350e50288a561a
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2501/out-retry/candidate.patch)
blob=468a7326b519f29db203a847c7267eeb00f4b0f1;test "$(git hash-object "$work/zeros3.go")" = "$blob"
python studies/3314/materialize.py "$work/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3314 '^(TestBacklogNativeRecallGroupSeed3314|TestBacklogNativeRecallGroup2501)$' producer_guard235_test.go owner_helpers1467_test.go studies/3314/out
