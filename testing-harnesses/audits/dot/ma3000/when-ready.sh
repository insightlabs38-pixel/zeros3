#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>native-stage-0329.lock
flock -w 2200 8
test "$(cat ma2999/run.exit)" = 0
grep -q 'MA2999 complete scans=90 signed=12' ma2999/raw/compact.log
flock -u 8
exec bash ma3000/run.sh
