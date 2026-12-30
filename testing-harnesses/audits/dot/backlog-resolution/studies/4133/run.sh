#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor" PYTHONDONTWRITEBYTECODE=1
bash studies/4133/acquire.sh "$base/zs-fasta4133" > studies/4133/out/acquire.txt
python studies/4133/experiment.py "$base/zs-fasta4133" > studies/4133/out/result.json
echo 0 > studies/4133/out/qualification.exit
