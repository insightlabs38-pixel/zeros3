#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4081/out/qualification.exit || exit 0
test "$(cat studies/4076/out/qualification.exit)" = 0
test "$(cat studies/4075/out/replay.exit)" = 0
test "$(cat studies/4077/out/reference.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4081.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/main" "$w/width"
jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4075/experiment.py "$w/main" "$jar" >"$w/main.json";cmp studies/4075/out/result.json "$w/main.json"
python studies/4077/experiment.py "$w/width" >"$w/width.json";cmp studies/4077/out/result.json "$w/width.json"
export ZS4081_MAIN="$w/main" ZS4081_WIDTH="$w/width"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";for n in 4005 4015 4032 4051 4076;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4076/out/final-engine.txt)
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4081/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4081 '^TestBacklogNativeORCIntegerBatch4081$' producer_guard235_test.go owner_helpers1467_test.go studies/4081/out
