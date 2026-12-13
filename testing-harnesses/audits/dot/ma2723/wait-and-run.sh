#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for _ in {1..180};do
  if [[ -f ma2720/run.exit ]];then
    test "$(cat ma2720/run.exit)" = 0
    exec bash ma2723/run.sh
  fi
  if grep -Eq 'phase .* exited [1-9]|FAILED' ma2720/driver.log;then exit 1;fi
  sleep 10
done
exit 2
