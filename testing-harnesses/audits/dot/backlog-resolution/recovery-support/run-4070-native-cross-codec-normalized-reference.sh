#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4070/out/qualification.exit || exit 0
test "$(cat studies/4058/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4070.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4068/producer.py "$w/input" "$jar" >"$w/manifest.json";cmp studies/4070/out/manifest.json "$w/manifest.json"
export ZS4070_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4070 '^TestBacklogNativeNormalizedORC4070$' owner_helpers1467_test.go studies/4070/out
