#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>native-stage-0329.lock
flock -w 2600 8
test "$(cat ma2998/run.exit)" = 0
grep -q 'MA2998 official archive signed=36' ma2998/raw/byte-proof.txt
flock -u 8
exec bash ma3001/run.sh
