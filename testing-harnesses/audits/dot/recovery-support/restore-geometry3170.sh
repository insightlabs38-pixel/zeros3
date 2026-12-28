#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root=/workspace/scratch/59970b1bf780/zs-geocomplex3141
mkdir -p "$root"
if ! test -f "$root/complex.parquet";then
 base64 -d studies/3170/fixture.b64 > "$root/complex.parquet.tmp"
 echo '271e9713c05eb7424dd90573bd13a5acd9b97dc95df402f95aae32f3b846ef71  '"$root/complex.parquet.tmp" | sha256sum -c -
 mv "$root/complex.parquet.tmp" "$root/complex.parquet"
fi
echo '271e9713c05eb7424dd90573bd13a5acd9b97dc95df402f95aae32f3b846ef71  '"$root/complex.parquet" | sha256sum -c -
