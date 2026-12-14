#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>native-stage-0329.lock
flock -w 2600 8
test "$(cat ma3020/run.exit)" = 0
test "$(grep -c 'MA3020 exact A errors=12 canceled=12' ma3020/raw/byte-proof.txt)" = 2
test "$(grep -Ec '^[0-9a-f]{64}  ../tmp/build-(amd64|arm64)$' ma3020/raw/build-artifacts.txt)" = 2
flock -u 8
exec bash ma3021/run.sh
