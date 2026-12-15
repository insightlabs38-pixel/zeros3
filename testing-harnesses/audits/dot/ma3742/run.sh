#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3742/run.exit || exit 0
bash ma3726/run.sh
test "$(cat ma3726/run.exit)" = 0
printf '0\n' >ma3742/run.exit
