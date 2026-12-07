#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma550"
exec 9>"$d/.small-native-compiler.lock";flock 9
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
duck="$d/ma492/wheels/duckdb-1.4.4-cp312-cp312-manylinux_2_26_x86_64.manylinux_2_28_x86_64.whl"
arrow="$d/ma495/wheels/pyarrow-22.0.0-cp312-cp312-manylinux_2_28_x86_64.whl"
sha256sum "$duck" "$arrow" | awk '{sub(/^.*\//,"",$2);print $1, $2}' >"$o/raw/wheels.sha256"
python3 -m pip install --no-index --no-deps --target "$tmp" "$duck" "$arrow" >"$o/raw/pip.log" 2>&1
PYTHONPATH="$tmp" python3 "$o/code/write_plain_paths.py" "$d/toolchain/go" "$d/lr254/input/curl-8.23.0.tar.gz" "$o/data" >"$o/raw/catalogs.tsv"
