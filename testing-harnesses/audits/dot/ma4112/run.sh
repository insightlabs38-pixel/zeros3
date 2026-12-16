#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4112/run.exit || exit 0
bash ma4082/run.sh
test "$(cat ma4082/run.exit)" = 0
printf '0\n' >ma4112/run.exit
