#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p tmp
while read -r sha size f; do
  if [[ -f "tmp/$f" && "$(git hash-object "tmp/$f")" == "$sha" ]]; then continue;fi
  tmp=$(mktemp "tmp/$f.XXXXXX")
  trap 'rm -f -- "$tmp"' EXIT
  curl -fsSL --max-time 30 "https://raw.githubusercontent.com/ipld/go-car/13fa3a695687535a07a5ff0dd190e9d6390ee594/v2/testdata/$f" -o "$tmp"
  [[ "$(git hash-object "$tmp")" == "$sha" && "$(wc -c <"$tmp")" == "$size" ]]
  mv -- "$tmp" "tmp/$f"
  trap - EXIT
done <manifest.txt
