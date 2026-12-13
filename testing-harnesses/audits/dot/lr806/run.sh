#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat lr803/run.exit)" = 0
sha256sum -c lr803/raw/references.sha256 >lr806/raw/refs.check
python3 lr806/victim_budget.py >lr806/raw/replay.csv 2>lr806/raw/qualification.log
test "$(wc -l <lr806/raw/replay.csv)" = 289
gzip -n -c lr806/raw/replay.csv >lr806/raw/replay.csv.gz
sha256sum lr806/raw/{replay.csv,replay.csv.gz,qualification.log} >lr806/raw/results.sha256
printf '0\n' >lr806/run.exit
