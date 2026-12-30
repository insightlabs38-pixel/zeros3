#!/usr/bin/env bash
set -euo pipefail
d=$1;mkdir -p "$d"
rev=d6242eb1a61366ad9a1ff8ad6b7a50680bf3d171
for row in  'airports.csv caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'  'cars.json f686a53678b21f4231e2f6a5ba7ce5761d9d39204fccdea1caa29fb8c460e319'  'seattle-weather.csv 0845078a290b48e3149ab8639966824110a251db4e06fc144c06ebb534af23be';do
 read -r f sha <<<"$row"
 if ! test -f "$d/$f";then curl -fsSL --retry 2 --max-time 60 "https://raw.githubusercontent.com/vega/vega-datasets/$rev/data/$f" -o "$d/$f";fi
 echo "$sha  $d/$f"|sha256sum -c -
done
python -c 'import pyarrow; assert pyarrow.__version__=="25.0.1",pyarrow.__version__'
