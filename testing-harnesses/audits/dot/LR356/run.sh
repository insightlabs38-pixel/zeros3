#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr356/tmp
export TMPDIR="$PWD/lr356/tmp"
df -T "$TMPDIR" >lr356/filesystem.txt
test "$(cat ma696/run.exit)" = 0
PYTHONPATH="$PWD/lr352" python3 lr356/passes.py ma696/capture >lr356/matrix.log
