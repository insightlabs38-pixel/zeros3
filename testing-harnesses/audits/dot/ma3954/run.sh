#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3954/run.exit || exit 0
bash ma3940/run.sh
test "$(cat ma3940/run.exit)" = 0
printf '0\n' >ma3954/run.exit
