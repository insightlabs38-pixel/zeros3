#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4091/out/qualification.exit || exit 0
test "$(cat studies/4083/out/qualification.exit)" = 0
test "$(cat studies/4090/out/reference.exit)" = 0
w=$(mktemp -d "$TMPDIR/git4091.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4082/producer.py "$w/base" >"$w/base.json";cmp studies/4082/out/result.json "$w/base.json"
python studies/4090/producer.py "$w/hold" >"$w/hold.json";cmp studies/4090/out/result.json "$w/hold.json"
# Loose object repositories are producer scratch, no longer needed for native verification.
rm -rf -- "$w/base/repo" "$w/hold/repo"
export ZS4091_BASE="$w/base/fixture.pack" ZS4091_HOLD="$w/hold/fixture.pack"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4091 '^TestBacklogNativeGitFrameClear4091$' producer_guard235_test.go owner_helpers1467_test.go studies/4091/out
