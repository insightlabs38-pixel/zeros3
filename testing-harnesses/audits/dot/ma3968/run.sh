#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3968/run.exit || exit 0
bash ma3958/run.sh
test "$(cat ma3958/run.exit)" = 0
printf '0\n' >ma3968/run.exit
