#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p lr869/raw
if [[ ! -s lr869/raw/model.json ]];then
 python3 lr869/replay.py ma3176/raw/native.log >lr869/raw/model.json.tmp
 mv lr869/raw/model.json.tmp lr869/raw/model.json
fi
