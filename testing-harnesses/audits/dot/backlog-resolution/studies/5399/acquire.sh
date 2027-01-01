#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")");d=/tmp/zs-ghcn5399;mkdir -p "$d"
for id in USW00023183 USW00014734 USW00014922;do
 f=$id.dly;if [[ ! -f "$d/$f" ]];then curl -fLsS --retry 2 --max-time 90 "https://www.ncei.noaa.gov/pub/data/ghcn/daily/all/$f" -o "$d/$f";fi
done
cd "$d";sha256sum -c "$r/out/source.sha256"
