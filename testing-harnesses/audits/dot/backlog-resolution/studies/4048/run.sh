#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4048.XXXXXX");trap 'rm -rf "$w"' EXIT
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor" python studies/4048/experiment.py "$w"
