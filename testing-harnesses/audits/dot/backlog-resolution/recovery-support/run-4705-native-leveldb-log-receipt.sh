#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4705/out/qualification.exit || exit 0
test "$(cat studies/4705/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/leveldb4705.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4703_ROOT="$w/input"
python studies/4703/restore.py "$ZS4703_ROOT"
python studies/4704/reference.py "$ZS4703_ROOT" >"$w/reference.json";cmp studies/4704/out/reference.json "$w/reference.json"
python studies/4705/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4705 '^TestLevelDBLegacyLog4705$' producer_guard235_test.go owner_helpers1467_test.go studies/4705/out
