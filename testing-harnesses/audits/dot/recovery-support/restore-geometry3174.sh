#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root=/workspace/scratch/59970b1bf780/zs-geo-unknown3174
mkdir -p "$root"
if ! test -f "$root/partial.parquet";then
 base64 -d studies/3174/fixture.b64 > "$root/partial.parquet.tmp"
 echo '92223408c2110649f7dfc9a5fc00534e409321bc01ad01ea0a5afd6b2b12fb94  '"$root/partial.parquet.tmp" | sha256sum -c -
 mv "$root/partial.parquet.tmp" "$root/partial.parquet"
fi
echo '92223408c2110649f7dfc9a5fc00534e409321bc01ad01ea0a5afd6b2b12fb94  '"$root/partial.parquet" | sha256sum -c -
