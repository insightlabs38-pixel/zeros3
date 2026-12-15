#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3760/run.exit || exit 0
bash ma3744/run.sh
test "$(cat ma3744/run.exit)" = 0
printf '0\n' >ma3760/run.exit
