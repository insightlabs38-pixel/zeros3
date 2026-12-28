#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3337/out/qualification.exit;then exit 0;fi
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
bash recovery-support/restore-har3332.sh
bash recovery-support/restore-fashion3319.sh
python studies/3337/raw_sources.py "$base" "$base/zs-vector-raw3337" > "$base/zs-vector-raw3337/manifest.json"
cmp "$base/zs-vector-raw3337/manifest.json" studies/3337/out/source.json
python studies/3337/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3337 '^TestBacklogNativeVectorPlane3337$' producer_guard235_test.go owner_helpers1467_test.go studies/3337/out
