#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")");d=/tmp/zs-tlc5398;mkdir -p "$d";f=yellow_tripdata_2025-01.parquet
if [[ ! -f "$d/$f" ]];then curl -fLsS --retry 2 --max-time 120 "https://d37ci6vzurychx.cloudfront.net/trip-data/$f" -o "$d/$f";fi
cd "$d";sha256sum -c "$r/out/source.sha256"
