#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
mkdir -p lr346/tmp
export TMPDIR="$r/lr346/tmp"
test "$(cat lr345/run.exit)" = 0
df -T "$TMPDIR" >lr346/filesystem.txt
python3 lr346/inline.py lr344/overlay.py ma680/entries >lr346/matrix.log
