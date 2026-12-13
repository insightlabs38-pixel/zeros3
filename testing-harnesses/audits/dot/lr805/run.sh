#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat lr803/run.exit)" = 0
sha256sum -c lr803/raw/references.sha256 >lr805/raw/references.log
python3 lr805/replay.py >lr805/raw/replay.csv
python3 lr805/summarize.py lr805/raw/replay.csv >lr805/raw/summary.json
test "$(wc -l <lr805/raw/replay.csv)" = 1081
gzip -n -c lr805/raw/replay.csv >lr805/raw/replay.csv.gz
sha256sum lr805/raw/{replay.csv,replay.csv.gz,summary.json} >lr805/raw/results.sha256
printf '0
' >lr805/run.exit
