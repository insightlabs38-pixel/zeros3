#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr353/tmp
export TMPDIR="$PWD/lr353/tmp"
df -T "$TMPDIR" >lr353/filesystem.txt
PYTHONPATH="$PWD/lr352" python3 lr353/preset.py ma678/entries >lr353/matrix.log
