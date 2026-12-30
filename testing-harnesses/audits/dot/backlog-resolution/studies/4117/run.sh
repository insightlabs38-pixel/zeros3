#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
w=$(mktemp -d /tmp/fasta-layout4117.XXXXXX);trap 'rm -rf "$w"' EXIT
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" > "$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$base/zs-genomic4094" > "$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
python studies/4117/experiment.py "$w" > studies/4117/out/result.json
echo 0 > studies/4117/out/qualification.exit
