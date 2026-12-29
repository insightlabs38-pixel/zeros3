#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4002/out/qualification.exit || exit 0
test "$(cat studies/3996/out/compare.exit)" = 0
test "$(cat studies/3998/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4002.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/3996/experiment.py "$w/input" >"$w/orc.json";cmp studies/3996/out/result.json "$w/orc.json"
python studies/4002/witness.py >"$w/witness.json";cmp studies/4002/out/witness.json "$w/witness.json"
export ZS4002_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4002 '^TestBacklogNativeORCFloatSeek4002$' owner_helpers1467_test.go studies/4002/out
