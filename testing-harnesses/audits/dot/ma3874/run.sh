#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3874/run.exit || exit 0
bash ma3846/run.sh
test "$(cat ma3846/run.exit)" = 0
printf '0\n' >ma3874/run.exit
