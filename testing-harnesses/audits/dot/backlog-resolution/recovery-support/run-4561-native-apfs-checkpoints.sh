#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4561/out/qualification.exit || exit 0
test "$(cat studies/4561/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/apfs4561.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4553/acquire.py "$base/zs-fs4553" >"$w/acquire.txt";cmp studies/4553/out/acquire.txt "$w/acquire.txt"
python studies/4557/acquire.py "$base/zs-apfs4557" >"$w/wheel.txt";cmp studies/4557/out/acquire.txt "$w/wheel.txt"
export ZS4553_INPUT="$base/zs-fs4553" PYTHONPATH="$base/zs-apfs4557/vendor"
python studies/4558/reference.py "$ZS4553_INPUT" >"$w/4558.json";cmp studies/4558/out/result.json "$w/4558.json"
python studies/4559/reference.py "$ZS4553_INPUT" >"$w/4559.json";cmp studies/4559/out/result.json "$w/4559.json"
python studies/4560/reference.py "$ZS4553_INPUT" >"$w/4560.json";cmp studies/4560/out/result.json "$w/4560.json"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4561 '^TestAPFSCheckpoint4561$' producer_guard235_test.go owner_helpers1467_test.go studies/4561/out
