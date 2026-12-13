#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for _ in {1..180}; do
  if [[ -f ma2717/run.exit ]]; then
    [[ "$(cat ma2717/run.exit)" = 0 ]]
    exec bash ma2718/run.sh
  fi
  if grep -Eq 'phase .* exited [1-9]|FAILED' ma2717/driver.log; then
    echo 'MA2717 qualification did not complete; preserve timing for later.'
    exit 1
  fi
  sleep 10
done
echo 'MA2717 qualification pending after bounded wait'
exit 2
