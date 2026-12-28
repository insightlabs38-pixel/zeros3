#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
bash recovery-support/restore-cog3067.sh
root=/workspace/scratch/59970b1bf780/zs-cog3062
stage=$(mktemp -d /tmp/zs-cog-physical.XXXXXX)
trap 'rm -rf -- "$stage"' EXIT
for f in tiled-deflate.tif cog-deflate.tif cog-big-zstd.tif cog-lzw.tif;do ln -s "$root/$f" "$stage/$f";done
python studies/3065/cog-decode.py "$stage" >"$stage/full.json"
cmp studies/3065/out/result.json "$stage/full.json"
python studies/3068/sparse-cog-decode.py "$root" >"$stage/sparse.json"
cmp studies/3068/out/result.json "$stage/sparse.json"
echo 'all actual TIFF physical data/overview/mask receipts exact'
