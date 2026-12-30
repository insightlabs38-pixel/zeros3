#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pysam4097-vendor" PYTHONDONTWRITEBYTECODE=1
w=$(mktemp -d /tmp/fai4121.XXXXXX);trap 'rm -rf "$w"' EXIT
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" > "$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$base/zs-genomic4094" > "$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
python studies/4121/experiment.py "$w" > studies/4121/out/result.json 2> studies/4121/out/stderr.txt || { rc=$?;echo "$rc" > studies/4121/out/qualification.exit;exit "$rc"; }
echo 0 > studies/4121/out/qualification.exit
