#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4794/out/qualification.exit || exit 0
test "$(cat studies/4794/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4794.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4792_ROOT="$w/input";python studies/4792/restore.py "$ZS4792_ROOT";python studies/4793/reference.py "$ZS4792_ROOT" > "$w/pg.json";cmp studies/4793/out/reference.json "$w/pg.json";python studies/4794/reference.py "$ZS4792_ROOT" > "$w/reference.json";cmp studies/4794/out/reference.json "$w/reference.json"
python studies/4794/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4794 '^TestPostgresPhysicalPages4794$' producer_guard235_test.go owner_helpers1467_test.go studies/4794/out
