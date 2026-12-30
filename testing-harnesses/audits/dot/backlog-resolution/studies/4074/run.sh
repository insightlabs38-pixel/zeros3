#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4074.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/source"
jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar"; then jar="$w/orc-tools-2.3.1-uber.jar"; python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor" python studies/4074/experiment.py "$w/source" "$jar"
