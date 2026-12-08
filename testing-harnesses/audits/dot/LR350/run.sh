#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr349/run.exit)" = 0
mkdir -p lr350/tmp
export TMPDIR="$r/lr350/tmp"
df -T "$TMPDIR" >lr350/filesystem.txt
python3 lr350/compact.py lr344/overlay.py ma680/entries >lr350/matrix.log
