#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4006.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/vendor" "$w/input"
python studies/4000/acquire.py "$w/vendor" >"$w/vendor.json";cmp studies/4000/out/vendor.json "$w/vendor.json"
export PYTHONPATH="$w/vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
python studies/4006/experiment.py "$w/input"
