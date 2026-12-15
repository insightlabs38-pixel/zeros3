#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3762/run.exit || exit 0
bash ma3746/run.sh
test "$(cat ma3746/run.exit)" = 0
printf '0\n' >ma3762/run.exit
