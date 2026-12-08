#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr357/tmp
export TMPDIR="$PWD/lr357/tmp"
df -T "$TMPDIR" >lr357/filesystem.txt
PYTHONPATH="$PWD/lr352" python3 lr357/pressure.py ma680/entries >lr357/matrix.log
