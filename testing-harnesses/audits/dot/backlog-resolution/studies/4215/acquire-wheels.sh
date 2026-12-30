#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-las4215
mkdir -p "$base/wheels" "$base/vendor"
python -m pip download --no-deps --only-binary=:all: --dest "$base/wheels" laspy==2.7.0 lazrs==0.9.0
(cd "$base/wheels";sha256sum -c /tmp/zs-resume/studies/4215/out/wheels.sha256)
python -m pip install --no-deps --no-index --target "$base/vendor" "$base"/wheels/*.whl
