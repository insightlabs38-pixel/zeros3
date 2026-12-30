#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
out="$1";mkdir -p "$out"
while IFS=$'\t' read -r file size;do
 p="$out/$file";sha=$(awk -v f="$file" '$2==f{print $1}' studies/4252/out/source.sha256)
 test "${#sha}" = 64
 if ! test -f "$p" || ! echo "$sha  $p"|sha256sum -c --status;then
  curl --fail --location --silent --show-error --max-time 90 "https://mast.stsci.edu/api/v0.1/Download/file?uri=mast:TESS/product/$file" -o "$p.tmp"
  test "$(stat -c%s "$p.tmp")" = "$size";echo "$sha  $p.tmp"|sha256sum -c --status;mv "$p.tmp" "$p"
 fi
 printf '%s  %s\n' "$sha" "$file"
done <studies/4252/sources.tsv
