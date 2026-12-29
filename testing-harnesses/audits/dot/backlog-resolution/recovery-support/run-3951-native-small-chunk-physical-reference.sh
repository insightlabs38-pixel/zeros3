#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3951/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/cdc3951.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/3932" "$w/3946"
python studies/3932/experiment.py "$w/3932" >"$w/sql.json";cmp studies/3932/out/result.json "$w/sql.json"
python studies/3946/experiment.py "$w/3932" "$w/3946" >"$w/pq.json";cmp studies/3946/out/result.json "$w/pq.json"
export ZS3951_INPUT="$w"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3951 '^TestBacklogNativeSmallChunkPhysical3951$' owner_helpers1467_test.go studies/3951/out
