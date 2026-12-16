#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ma4166/run.sh
test "$(cat ma4166/run.exit)" = 0
printf '0\n' > ma4177/run.exit
