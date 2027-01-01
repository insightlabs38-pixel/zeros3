#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")");d=/tmp/zs-tlc5397;mkdir -p "$d"
for month in 01 09;do
 f=green_tripdata_2025-$month.parquet
 if [[ ! -f "$d/$f" ]];then curl -fLsS --retry 2 --max-time 90 "https://d37ci6vzurychx.cloudfront.net/trip-data/$f" -o "$d/$f";fi
done
cd "$d";sha256sum -c "$r/out/source.sha256"
