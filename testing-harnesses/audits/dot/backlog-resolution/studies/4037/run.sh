#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
PYTHONDONTWRITEBYTECODE=1 python studies/4037/experiment.py "$base/zs-dot.xdz0Ui/toolchain/go/src"
