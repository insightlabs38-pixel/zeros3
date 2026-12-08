#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";mkdir -p lr360/tmp;export TMPDIR="$PWD/lr360/tmp"
df -T "$TMPDIR" >lr360/filesystem.txt
PYTHONPATH="$PWD/lr352" python3 lr360/batch.py ma696/capture >lr360/matrix.log
