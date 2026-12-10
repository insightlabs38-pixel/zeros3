#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
while IFS=$'\t' read -r family owner tag pin; do
 test -n "$family" && test -n "$pin"
 file="ma849/archives/$tag.tar.gz"
 if [ ! -s "$file" ]; then
  curl --proto '=https' -fsSL --retry 2 --connect-timeout 7 --max-time 32 "https://codeload.github.com/$owner/tar.gz/$pin" -o "$file.part"
  gzip -t "$file.part"
  mv "$file.part" "$file"
 fi
 printf '%s %s %s ' "$family" "$tag" "$pin"
 sha256sum "$file"
done <ma849/inputs.tsv
