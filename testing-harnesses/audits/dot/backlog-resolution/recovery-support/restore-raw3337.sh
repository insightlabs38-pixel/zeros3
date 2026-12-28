#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
mkdir -p "$base/zs-har3332" "$base/zs-fashion3319" "$base/zs-vector-raw3337"
if ! test -f "$base/zs-har3332/har.zip";then curl -fL --connect-timeout 20 --max-time 120 'https://archive.ics.uci.edu/static/public/240/human+activity+recognition+using+smartphones.zip' -o "$base/zs-har3332/har.zip";fi
echo 'c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031  har.zip' | (cd "$base/zs-har3332";sha256sum -c)
if ! test -f "$base/zs-fashion3319/t10k-images-idx3-ubyte.gz";then curl -fLsS --max-time 60 'https://raw.githubusercontent.com/zalandoresearch/fashion-mnist/b2617bb6d3ffa2e429640350f613e3291e10b141/data/fashion/t10k-images-idx3-ubyte.gz' -o "$base/zs-fashion3319/t10k-images-idx3-ubyte.gz";fi
echo '346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073  t10k-images-idx3-ubyte.gz' | (cd "$base/zs-fashion3319";sha256sum -c)
python studies/3337/raw_sources.py "$base" "$base/zs-vector-raw3337" > "$base/zs-vector-raw3337/manifest.json"
cmp "$base/zs-vector-raw3337/manifest.json" studies/3337/out/source.json
