#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
out="$1";mkdir -p "$out"
while IFS=$'\t' read -r file size;do
 p="$out/$file";if ! test -f "$p" || test "$(stat -c%s "$p")" != "$size";then
 curl --fail --location --silent --show-error --max-time 90 "https://mast.stsci.edu/api/v0.1/Download/file?uri=mast:TESS/product/$file" -o "$p.tmp"
 test "$(stat -c%s "$p.tmp")" = "$size";head -c 8 "$p.tmp"|grep -q '^SIMPLE';mv "$p.tmp" "$p"
 fi
 sha256sum "$p"|sed "s@  .*/@  @"
done <studies/4252/sources.tsv
