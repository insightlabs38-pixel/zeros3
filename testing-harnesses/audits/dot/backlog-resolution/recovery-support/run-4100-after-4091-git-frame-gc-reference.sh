#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4100/out/qualification.exit || exit 0
test "$(cat studies/4091/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/git4100.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4090/producer.py "$w/input" >"$w/manifest.json";cmp studies/4090/out/result.json "$w/manifest.json";rm -rf -- "$w/input/repo"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4091/out/candidate.patch)
blob=92b8dda212f65e32142ad3404687baebcaaf1d20
test "$(git hash-object "$w/zeros3.go")" = "$blob"
export ZS4100_INPUT="$w/input/fixture.pack"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4100 '^TestBacklogNativeGitFrameGCCost4100$' owner_helpers1467_test.go studies/4100/out
