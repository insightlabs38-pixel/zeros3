#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1074/run.exit || exit 0
test "$(cat lr1070/run.exit)" = 0
. ./run-tools/run_phase.sh
mkdir -p lr1074/raw
python3 lr1074/prepare.py lr1070/replay_generated.py lr1074/replay_generated.py
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1074/replay_generated.py lr1012/{trace.py,fsspec.json} lr1018/reader.json)"
run_phase focus lr1074/raw/focus.log python3 lr1074/replay_generated.py
test "$(wc -l <lr1074/raw/focus.log)" = 136
printf '0
' >lr1074/run.exit
