#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3774/run.exit || exit 0
bash ma3756/run.sh
test "$(cat ma3756/run.exit)" = 0
printf '0\n' >ma3774/run.exit
