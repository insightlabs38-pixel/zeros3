#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4062/run.exit || exit 0
bash ma4048/run.sh
test "$(cat ma4048/run.exit)" = 0
printf '0\n' >ma4062/run.exit
