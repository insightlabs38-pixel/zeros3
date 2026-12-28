#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export PYTHONPATH=/workspace/scratch/59970b1bf780/zs-array2093-vendor
python verify.py fixtures/batch.bin /tmp/zs-resume/studies/2343/fixtures/latest.h5 >out/external.json
echo 0 >out/external.exit
sha256sum fixtures/batch.bin verify.py >out/external.sha256
