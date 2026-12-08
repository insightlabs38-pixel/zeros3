#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr354/tmp
export TMPDIR="$PWD/lr354/tmp"
df -T "$TMPDIR" >lr354/filesystem.txt
PYTHONPATH="$PWD/lr352" python3 lr354/mutable.py ma680/entries >lr354/matrix.log
