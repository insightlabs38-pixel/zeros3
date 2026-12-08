#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat ma680/run.exit)" = 0
mkdir -p lr344/tmp
export TMPDIR="$r/lr344/tmp"
df -T "$TMPDIR" >lr344/filesystem.txt
python3 lr344/overlay.py ma680/entries >lr344/matrix.log
