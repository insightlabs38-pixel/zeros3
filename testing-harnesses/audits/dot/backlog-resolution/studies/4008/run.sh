#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4008.XXXXXX");trap 'rm -rf "$w"' EXIT
export PYTHONPATH="$base/zs-pyorc4000-vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
python studies/4008/experiment.py "$w"
