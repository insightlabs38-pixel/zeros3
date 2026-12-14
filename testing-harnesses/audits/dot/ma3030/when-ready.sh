#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>native-stage-0329.lock
flock -w 2400 8
for stage in ma3028 ma3029;do
 test "$(cat "$stage/run.exit")" = 0
 test "$(grep -Ec '^[0-9a-f]{64}  ../tmp/build-(amd64|arm64)$' "$stage/raw/build-artifacts.txt")" = 2
done
test "$(grep -c 'MA3029 signed single-digest comparisons exact=18' ma3029/raw/byte-proof.txt)" = 2
flock -u 8
exec bash ma3030/run.sh
