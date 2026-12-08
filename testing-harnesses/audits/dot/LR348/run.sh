#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test "$(cat lr347/run.exit)" = 0
mkdir -p lr348/tmp
export TMPDIR="$r/lr348/tmp"
df -T "$TMPDIR" >lr348/filesystem.txt
python3 lr348/leases.py lr344/overlay.py ma680/entries >lr348/matrix.log
