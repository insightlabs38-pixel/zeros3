#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3912/run.exit || exit 0
bash ma3894/run.sh
test "$(cat ma3894/run.exit)" = 0
printf '0\n' >ma3912/run.exit
