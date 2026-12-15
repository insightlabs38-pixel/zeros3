#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -e ma4072/run.exit || exit 0
bash ma4056/run.sh
bash ma4058/run.sh
test "$(cat ma4056/run.exit)" = 0
test "$(cat ma4058/run.exit)" = 0
printf '0\n' >ma4072/run.exit
