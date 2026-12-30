#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
bash studies/4144/acquire.sh "$base/zs-fastq4144"
(cd "$base/zs-fastq4144";sha256sum -c /tmp/zs-resume/studies/4144/out/source.sha256)
set +e
python studies/4144/experiment.py "$base/zs-fastq4144" > studies/4144/out/result.json 2>studies/4144/out/error.txt
x=$?
set -e
echo "$x" > studies/4144/out/qualification.exit
exit "$x"
