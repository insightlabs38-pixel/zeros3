#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3782/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3780
blob=$(git hash-object /tmp/zs-base235/zeros3.go);test "$blob" = 1baf52aba7b0f17a40d9b176629462465becff13
w=$(mktemp -d "$TMPDIR/closure3782.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3781/reference.py "$base/zs-training3780-a" studies/3780/out/producer.json "$base/zs-checkpoint3781-a" >"$w/result.json";cmp studies/3781/out/result.json "$w/result.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3782 '^TestBacklogNativeCheckpointClosure3782$' owner_helpers1467_test.go studies/3782/out
