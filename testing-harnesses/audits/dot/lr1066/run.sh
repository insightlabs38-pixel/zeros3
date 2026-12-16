#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1066/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p lr1066/raw
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1066/replay.py lr1012/trace.py lr1018/reader.json)"
run_phase focus lr1066/raw/focus.log python3 lr1066/replay.py
test "$(wc -l <lr1066/raw/focus.log)" = 6
printf '0\n' >lr1066/run.exit
