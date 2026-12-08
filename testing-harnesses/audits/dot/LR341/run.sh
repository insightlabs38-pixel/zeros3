#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
mkdir -p lr341/tmp
export TMPDIR="$r/lr341/tmp"
test "$(cat ma680/run.exit)" = 0
df -T "$TMPDIR" >lr341/filesystem.txt
python3 lr341/screen.py lr340/screen.py ma680/entries >lr341/matrix.log 2>&1
