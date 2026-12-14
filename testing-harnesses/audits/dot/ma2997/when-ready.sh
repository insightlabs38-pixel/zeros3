#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
# If MA2996 did not finish cleanly, do not start the successor.
exec 8>native-stage-0329.lock
flock -w 1800 8
test "$(cat ma2996/run.exit)" = 0
grep -q 'MA2996 complete signed=108' ma2996/raw/compact.log
flock -u 8
exec bash ma2997/run.sh
