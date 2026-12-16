#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr1050/run.exit || exit 0
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(python3 -V);$(sha256sum lr1050/experiment.py);freelist-role-split"
run_phase logic lr1050/result.json python3 lr1050/experiment.py
python3 - <<'PY'
import json
r=json.load(open('lr1050/result.json'))
assert len(r['panels'])==32 and all(len(p['states'])==5 for p in r['panels'])
PY
printf '0\n' >lr1050/run.exit
