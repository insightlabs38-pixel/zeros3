#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4002/run.exit || exit 0
bash ma3988/run.sh
test "$(cat ma3988/run.exit)" = 0
printf '0\n' >ma4002/run.exit
