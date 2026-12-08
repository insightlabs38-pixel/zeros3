#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
mkdir -p lr340/tmp
export TMPDIR="$r/lr340/tmp"
test "$(cat ma678/run.exit)" = 0
df -T "$TMPDIR" >lr340/filesystem.txt
python3 lr340/screen.py ma678/entries >lr340/matrix.log 2>&1
