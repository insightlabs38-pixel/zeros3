#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1068/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p lr1068/raw
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1068/replay.py lr1066/replay.py lr1018/reader.json lr1012/{trace.py,fsspec.json})"
run_phase focus lr1068/raw/focus.log python3 lr1068/replay.py
test "$(wc -l <lr1068/raw/focus.log)" = 24
printf '0\n' >lr1068/run.exit
