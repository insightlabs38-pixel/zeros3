#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4802/out/qualification.exit || exit 0
test "$(cat studies/4802/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4802.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4802_ROOT="$w/wire";python studies/4800/restore.py "$w/input";python studies/4802/fixture.py "$w/input" "$ZS4802_ROOT" > "$w/reference.json";cmp studies/4802/out/reference.json "$w/reference.json"
python studies/4802/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4802 '^TestPostgresPGLZRange4802$' producer_guard235_test.go owner_helpers1467_test.go studies/4802/out
