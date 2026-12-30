#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4147_INPUT="$base/zs-gltf4147" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4150/out/qualification.exit || exit 0
test "$(cat studies/4125/out/qualification.exit)" = 0
bash studies/4147/acquire.sh "$ZS4147_INPUT"
(cd "$ZS4147_INPUT";sha256sum -c /tmp/zs-resume/studies/4147/out/source.sha256)
w=$(mktemp -d "$TMPDIR/glb-family4150.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4150/partition.py "$ZS4147_INPUT" >"$w/partition.json";cmp studies/4150/out/partition-manifest.json "$w/partition.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129 4125;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4125/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4150 '^TestBacklogNativeGLBFamilyReference4150$' owner_helpers1467_test.go studies/4150/out
