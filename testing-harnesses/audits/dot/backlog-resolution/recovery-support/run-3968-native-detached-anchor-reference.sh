#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3968/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/anchor3968.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/sql"
python studies/3932/experiment.py "$w/sql" >"$w/sql.json";cmp studies/3932/out/result.json "$w/sql.json"
export ZS3968_SQLITE="$w/sql"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3968 '^TestBacklogNativeDetachedAnchorReference3968$' owner_helpers1467_test.go studies/3968/out
