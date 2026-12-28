#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export PYTHONPATH=/workspace/scratch/59970b1bf780/zs-array2093-vendor
python oracle.py /tmp/zs-resume/studies/1937/data >out/oracle.json
echo 0 >out/oracle.exit
sha256sum oracle.py out/oracle.json >out/oracle.sha256
