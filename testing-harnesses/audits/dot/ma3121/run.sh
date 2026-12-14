#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ma3121/verify-source.sh
printf '0\n' >ma3121/run.exit
