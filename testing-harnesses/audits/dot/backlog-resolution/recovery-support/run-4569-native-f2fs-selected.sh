#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4569/out/qualification.exit || exit 0
test "$(cat studies/4569/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/f2fs4569.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4539/acquire.py "$base/zs-fs4539" >"$w/acquire.txt";cmp studies/4539/out/acquire.txt "$w/acquire.txt"
python studies/4569/restore.py "$w" >"$w/restore.txt";cmp studies/4569/out/restore.txt "$w/restore.txt"
python studies/4567/reference.py "$base/zs-fs4539" "$w" >"$w/external.json";cmp studies/4567/out/result.json "$w/external.json"
python studies/4568/reference.py "$w" >"$w/independent.json";cmp studies/4568/out/result.json "$w/independent.json"
export ZS4566_INPUT="$w"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4569 '^TestF2FSSelected4569$' producer_guard235_test.go owner_helpers1467_test.go studies/4569/out
