#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4045.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/source"
python studies/4045/acquire.py "$w/orc-tools-2.3.1-uber.jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json"
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor" python studies/4045/experiment.py "$w/source" "$w/orc-tools-2.3.1-uber.jar"
