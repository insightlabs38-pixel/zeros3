#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr350/run.exit)" = 0
mkdir -p lr351/tmp
export TMPDIR="$r/lr351/tmp"
df -T "$TMPDIR" >lr351/filesystem.txt
python3 lr351/arbitrate.py lr344/overlay.py ma680/entries >lr351/matrix.log
