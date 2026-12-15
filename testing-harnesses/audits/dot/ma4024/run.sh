#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4024/run.exit || exit 0
bash ma4010/run.sh
test "$(cat ma4010/run.exit)" = 0
printf '0\n' >ma4024/run.exit
