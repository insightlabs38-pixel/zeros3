#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p raw
if [[ ! -s raw/synthetic.json ]];then
 python3 replay.py >raw/synthetic.json.tmp
 mv raw/synthetic.json.tmp raw/synthetic.json
fi
if [[ "$(cat ../ma3170/run.exit 2>/dev/null)" == 0 && ! -s raw/signed.json ]];then
 python3 replay.py --signed ../ma3170/raw/ranges.txt >raw/signed.json.tmp
 mv raw/signed.json.tmp raw/signed.json
fi
