#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$PWD/lr352"
mkdir -p "$d/tmp"
export TMPDIR="$d/tmp"
df -T "$d/tmp" >"$d/filesystem.txt"
python3 "$d/groups.py" ma678/entries >"$d/matrix.log"
