#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
bash studies/4147/acquire.sh "$base/zs-gltf4147"
(cd "$base/zs-gltf4147";sha256sum -c /tmp/zs-resume/studies/4147/out/source.sha256)
set +e
python studies/4147/experiment.py "$base/zs-gltf4147" > studies/4147/out/result.json 2>studies/4147/out/error.txt
x=$?
set -e
echo "$x" > studies/4147/out/qualification.exit
exit "$x"
