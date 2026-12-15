#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma4042/run.exit || exit 0
bash ma4026/run.sh
test "$(cat ma4026/run.exit)" = 0
printf '0\n' >ma4042/run.exit
