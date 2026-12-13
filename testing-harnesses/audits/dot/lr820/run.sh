#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 3600 9
python3 lr820/pack_columns.py natural=ma2755/tmp/fixture-release/store history=ma2755/tmp/fixture-history/store wide=ma2788/tmp/wide-fixture tiny=ma2777/tmp/archive-fixture cold=ma2785/tmp/cold-fixture large=ma2768/tmp/fixture-large >lr820/raw/pack-columns.json
