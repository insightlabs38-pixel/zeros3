#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-zarr4086-vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
if ! python -c 'import zarr;assert zarr.__version__=="2.18.7"' >/dev/null;then mkdir -p "$base/zs-zarr4086-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-zarr4086-vendor" -r studies/4086/requirements.txt;fi
w=$(mktemp -d "$base/zs-native-stage-tmp/orc4086.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/source";jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4086/producer.py "$w/source" "$jar"
