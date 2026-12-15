#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3928/run.exit || exit 0
bash ma3920/run.sh
test "$(cat ma3920/run.exit)" = 0
printf '0\n' >ma3928/run.exit
