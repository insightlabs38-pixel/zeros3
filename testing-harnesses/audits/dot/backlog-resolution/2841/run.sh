#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export PYTHONPATH=/workspace/scratch/59970b1bf780/zs-array2093-vendor
python producer.py /workspace/scratch/59970b1bf780/zs-weather2841-fixtures >out/oracle.json
echo 0 >out/qualification.exit
sha256sum producer.py out/oracle.json >out/inputs.sha256
