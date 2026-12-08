#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr355/tmp
export TMPDIR="$PWD/lr355/tmp"
df -T "$TMPDIR" >lr355/filesystem.txt
test "$(cat ma696/run.exit)" = 0
PYTHONPATH="$PWD/lr352" python3 lr355/incarnation.py ma696/capture >lr355/matrix.log
