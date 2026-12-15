#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3924/run.exit || exit 0
bash ma3918/run.sh
test "$(cat ma3918/run.exit)" = 0
printf '0\n' >ma3924/run.exit
