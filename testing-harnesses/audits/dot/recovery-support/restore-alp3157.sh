#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root=/workspace/scratch/59970b1bf780/zs-alp3157
mkdir -p "$root"
if ! test -f "$root/alp_extended.zstd.parquet";then
 base64 -d studies/3157/fixture.b64 > "$root/alp_extended.zstd.parquet.tmp"
 echo 'b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0  '"$root/alp_extended.zstd.parquet.tmp" | sha256sum -c -
 mv "$root/alp_extended.zstd.parquet.tmp" "$root/alp_extended.zstd.parquet"
fi
echo 'b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0  '"$root/alp_extended.zstd.parquet" | sha256sum -c -
test "$(git hash-object "$root/alp_extended.zstd.parquet")" = 56e7a923287e31692e1bc794341e5a92b7a0afeb
