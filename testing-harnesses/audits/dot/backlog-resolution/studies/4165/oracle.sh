#!/usr/bin/env bash
set -euo pipefail
d="$1";mkdir -p "$d"
wheel=cbor2-6.3.0-cp312-cp312-manylinux_2_28_x86_64.whl
if ! test -f "$d/$wheel";then python -m pip download --no-deps --disable-pip-version-check -d "$d" cbor2==6.3.0;fi
(cd "$d";sha256sum -c /tmp/zs-resume/studies/4165/out/oracle-wheel.sha256)
if ! PYTHONPATH="$d/vendor" python -c 'import importlib.metadata;assert importlib.metadata.version("cbor2")=="6.3.0"' 2>/dev/null;then
 python -m pip install --no-index --no-deps --disable-pip-version-check --target "$d/vendor" "$d/$wheel"
fi
