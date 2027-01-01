#!/usr/bin/env bash
set -euo pipefail
dir=/tmp/zs-openzl5382-wheels;target=/tmp/zs-openzl5382-py
mkdir -p "$dir" "$target"
name=openzl-0.3.0-cp312-abi3-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl
if [[ ! -f "$dir/$name" ]];then python -m pip download --no-deps --only-binary=:all: -d "$dir" openzl==0.3.0;fi
printf '1f5fe4de05dda960da35165bededf4a13231a3fe75df869a798d7c53f7261af7  %s\n' "$dir/$name"|sha256sum -c -
if [[ ! -f "$target/openzl/ext.abi3.so" ]];then python -m pip install --no-deps --target "$target" "$dir/$name";fi
PYTHONPATH="$target" python -c 'import openzl.ext as z;assert z.LIBRARY_VERSION_NUMBER==300 and z.MAX_FORMAT_VERSION==27'
