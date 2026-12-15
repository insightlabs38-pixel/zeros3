#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4022/run.exit || exit 0
bash ma4008/run.sh
test "$(cat ma4008/run.exit)" = 0
printf '0\n' >ma4022/run.exit
