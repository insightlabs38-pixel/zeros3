#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1070/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p lr1070/raw
python3 lr1070/prepare.py lr1064/replay.py lr1070/replay_generated.py
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1070/replay_generated.py lr1012/{trace.py,fsspec.json} lr1018/reader.json)"
run_phase focus lr1070/raw/focus.log python3 lr1070/replay_generated.py
test "$(wc -l <lr1070/raw/focus.log)" = 56
printf '0
' >lr1070/run.exit
