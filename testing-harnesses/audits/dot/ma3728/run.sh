#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3728/run.exit || exit 0
test "$(cat ma3712/run.exit)" = 0
bash ma3714/run.sh
test "$(cat ma3714/run.exit)" = 0
printf '0\n' >ma3728/run.exit
