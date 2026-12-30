#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
python studies/4124/experiment.py "$base/zs-genomic4088" /tmp/zs-base235/zeros3.go > studies/4124/out/result.json
echo 0 > studies/4124/out/qualification.exit
