#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4034/run.exit || exit 0
bash ma4018/run.sh
test "$(cat ma4018/run.exit)" = 0
printf '0\n' >ma4034/run.exit
