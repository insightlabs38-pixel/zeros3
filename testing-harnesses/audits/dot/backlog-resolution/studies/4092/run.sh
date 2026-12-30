#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d "$base/zs-native-stage-tmp/fasta4092.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4088/acquire.sh "$base/zs-genomic4088" >&2
python studies/4092/experiment.py "$w/input" "$base/zs-genomic4088"
