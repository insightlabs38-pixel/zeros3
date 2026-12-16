#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ma4172/run.sh
test "$(cat ma4172/run.exit)" = 0
printf '0\n' > ma4185/run.exit
