#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr358/tmp
export TMPDIR="$PWD/lr358/tmp"
df -T "$TMPDIR" >lr358/filesystem.txt
test "$(cat ma696/run.exit)" = 0
PYTHONPATH="$PWD/lr352" python3 lr358/hybrid.py ma696/capture >lr358/matrix.log
