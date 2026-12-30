#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
PYTHONPATH="$base/zs-lmdb4686/1.7.5" python studies/4694/reference.py "${1:-$base}" | cmp studies/4694/out/result.json -
