#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3736/run.exit || exit 0
bash ma3722/run.sh
test "$(cat ma3722/run.exit)" = 0
printf '0\n' >ma3736/run.exit
