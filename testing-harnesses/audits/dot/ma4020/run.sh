#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4020/run.exit || exit 0
bash ma4006/run.sh
test "$(cat ma4006/run.exit)" = 0
printf '0\n' >ma4020/run.exit
