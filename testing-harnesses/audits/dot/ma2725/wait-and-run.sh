#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for _ in {1..180};do
  if [[ -f ma2715/run.exit ]];then
    test "$(cat ma2715/run.exit)" = 0
    exec bash ma2725/run.sh
  fi
  sleep 10
done
exit 2
