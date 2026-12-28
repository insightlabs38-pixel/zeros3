#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
python studies/2964/restore-source.py /workspace/scratch/59970b1bf780
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2964 '^TestBacklogNativeTileDBGroupCapture2964$' owner_helpers1467_test.go studies/2964/out >studies/2964/out-launch.txt 2>&1
PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2964/verify.py /workspace/scratch/59970b1bf780/zs-tiledb-group-native2964 studies/2959/out/result.json studies/2918/out/result.json >studies/2964/out/external.json
