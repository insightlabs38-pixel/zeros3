#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ ! -f ma3810/run.exit ]];then bash ma3810/run.sh;fi
test "$(cat ma3810/run.exit)" = 0
printf '0\n' >ma3840/run.exit
