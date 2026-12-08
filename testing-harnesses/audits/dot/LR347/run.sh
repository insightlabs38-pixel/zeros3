#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr346/run.exit)" = 0
mkdir -p lr347/tmp
export TMPDIR="$r/lr347/tmp"
df -T "$TMPDIR" >lr347/filesystem.txt
python3 lr347/crash.py lr344/overlay.py ma680/entries >lr347/matrix.log
