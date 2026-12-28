#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p out
export PYTHONPATH=/workspace/scratch/59970b1bf780/zs-array2093-vendor
python --version >out/python-version.txt
sha256sum reference.py /tmp/zs-resume/studies/2343/fixtures/latest.h5 >out/inputs.sha256
set +e
python reference.py /tmp/zs-resume/studies/2343/fixtures/latest.h5 "$PWD/fixtures" >out/panel.jsonl 2>out/error.txt
status=$?
set -e
echo "$status" >out/qualification.exit
exit "$status"
