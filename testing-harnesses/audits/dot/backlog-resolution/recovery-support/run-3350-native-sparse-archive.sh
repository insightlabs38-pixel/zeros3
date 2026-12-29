#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3350/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-sparse3345.sh
python studies/3350/source.py "$base/zs-sparse3345" > "$base/zs-sparse3345/source3350.json"
cmp "$base/zs-sparse3345/source3350.json" studies/3350/out/source.json
python studies/3350/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3350 '^TestBacklogNativeSparseCount3350$' producer_guard235_test.go owner_helpers1467_test.go studies/3350/out
