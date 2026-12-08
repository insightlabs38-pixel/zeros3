#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr344/run.exit)" = 0
mkdir -p lr345/tmp
export TMPDIR="$r/lr345/tmp"
df -T "$TMPDIR" >lr345/filesystem.txt
python3 lr345/compare.py lr344/overlay.py ma680/entries >lr345/matrix.log
