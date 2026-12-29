#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3491/out/qualification.exit;then exit 0;fi
if ! test -f "$base/zs-training3490-a/17-4/state.safetensors";then
 python -m pip install --no-deps --target "$base/zs-train3490-deps" 'safetensors==0.7.0' --disable-pip-version-check
 PYTHONPATH="$base/zs-train3490-deps" OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 python studies/3490/producer.py "$base/zs-training3490-a" > studies/3491/out/producer-restore.json
 cmp studies/3490/out/producer.json studies/3491/out/producer-restore.json
fi
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3491 '^TestBacklogNativeTrainingProtection3491$' owner_helpers1467_test.go studies/3491/out
