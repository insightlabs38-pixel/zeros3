#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1064/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p lr1064/raw
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1064/replay.py lr1012/{trace.py,fsspec.json} lr1018/reader.json)"
run_phase focus lr1064/raw/focus.log python3 lr1064/replay.py
test "$(wc -l <lr1064/raw/focus.log)" = 30
printf '0\n' >lr1064/run.exit
