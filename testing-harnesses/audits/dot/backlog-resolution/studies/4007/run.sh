#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-4007.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/vendor" "$w/input"
python studies/4000/acquire.py "$w/vendor" >"$w/vendor.json";cmp studies/4000/out/vendor.json "$w/vendor.json"
python studies/4007/acquire.py "$w/input" >"$w/fixtures.json"
if test -f studies/4007/out/vendor.json;then cmp studies/4007/out/vendor.json "$w/fixtures.json";else cp "$w/fixtures.json" studies/4007/out/vendor.json;fi
export PYTHONPATH="$w/vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
python studies/4007/experiment.py "$w/input"
