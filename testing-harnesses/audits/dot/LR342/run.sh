#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr341/run.exit)" = 0
mkdir -p lr342/tmp
export TMPDIR="$r/lr342/tmp"
df -T "$TMPDIR" >lr342/filesystem.txt
python3 lr342/selective.py lr340/screen.py ma680/entries >lr342/matrix.log
