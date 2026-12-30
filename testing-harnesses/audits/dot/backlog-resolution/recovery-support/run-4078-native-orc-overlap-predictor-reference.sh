#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4078/out/qualification.exit || exit 0
test "$(cat studies/4073/out/qualification.exit)" = 0
test "$(cat studies/4069/out/replay.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4078.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4067/producer.py "$w/input" >"$w/producer.json";cmp studies/4067/out/producer.json "$w/producer.json"
python studies/4069/manifest.py "$w/producer.json" >"$w/manifest.json";cmp studies/4078/out/manifest.json "$w/manifest.json"
export ZS4078_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4078 '^TestBacklogNativeNormalizedORC4078$' owner_helpers1467_test.go studies/4078/out
