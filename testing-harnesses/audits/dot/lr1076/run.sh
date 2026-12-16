#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1076/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p lr1076/raw
export AUDIT_INPUT_KEY="$(python3 --version);$(sha256sum lr1076/replay.py ma4468/materialize.py lr1018/reader.json lr1012/trace.py)"
run_phase focus lr1076/raw/focus.log python3 lr1076/replay.py
test "$(grep -c '"programs"' lr1076/raw/focus.log)" = 2
printf '0
' >lr1076/run.exit
