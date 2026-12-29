#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4010/out/qualification.exit || exit 0
test "$(cat studies/4009/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4010.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4009/experiment.py "$w/input" >"$w/result.json";cmp studies/4009/out/result.json "$w/result.json"
python studies/4010/plan.py "$w/input" >"$w/plan.json";cmp studies/4010/out/plan.json "$w/plan.json"
export ZS4010_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4010 '^TestBacklogNativeORCStripeCompose4010$' owner_helpers1467_test.go studies/4010/out
