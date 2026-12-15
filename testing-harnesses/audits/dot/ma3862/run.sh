#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3862/run.exit || exit 0
bash ma3832/run.sh
test "$(cat ma3832/run.exit)" = 0
printf '0\n' >ma3862/run.exit
