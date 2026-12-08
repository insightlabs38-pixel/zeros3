#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr348/run.exit)" = 0
mkdir -p lr349/tmp
export TMPDIR="$r/lr349/tmp"
df -T "$TMPDIR" >lr349/filesystem.txt
python3 lr349/copyforward.py lr344/overlay.py ma680/entries >lr349/matrix.log
