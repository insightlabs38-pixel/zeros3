#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
dest=/workspace/scratch/59970b1bf780/zs-har3332
mkdir -p "$dest"
if test -f "$dest/f32.parquet" && test -f "$dest/f64.parquet";then
 echo '148affbe8470b2fb976e984d8d6171c2d3923a7828c17bcd1d38ba3a37a8a5de  f32.parquet' | (cd "$dest";sha256sum -c)
 echo '7c73f2e81d9d7dc1f8e621c845deb3244ad9194cce0a03046bc9bc185b9522a6  f64.parquet' | (cd "$dest";sha256sum -c)
 exit 0
fi
if ! test -f "$dest/har.zip";then curl -fL --connect-timeout 20 --max-time 120 'https://archive.ics.uci.edu/static/public/240/human+activity+recognition+using+smartphones.zip' -o "$dest/har.zip";fi
echo 'c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031  har.zip' | (cd "$dest";sha256sum -c)
python studies/3332/producer.py "$dest/har.zip" "$dest" > "$dest/reproduced.json"
python - "$dest/reproduced.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]));y=json.load(open('studies/3332/out/result.json'))
for a,b in zip(x['receipts'],y['receipts']):
 a.pop('oracle_cpu');b.pop('oracle_cpu')
assert x==y
PY
