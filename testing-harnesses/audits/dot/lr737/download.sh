#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p fixture raw
for v in {19..24}; do
  name="curl-8.$v.0.tar.gz"
  if [[ ! -s "fixture/$name" ]]; then
    if [[ -s "../lr735/fixture/$name" ]]; then
      cp "../lr735/fixture/$name" "fixture/$name"
    else
      tmp="$(mktemp "fixture/.$name.XXXXXX")"
      curl -fsSL --connect-timeout 12 --max-time 60 --retry 1 "https://curl.se/download/$name" -o "$tmp"
      gzip -t "$tmp"
      mv "$tmp" "fixture/$name"
    fi
  fi
  gzip -t "fixture/$name"
done
if [[ -s raw/archives.sha256 ]]; then
 (cd fixture; sha256sum -c ../raw/archives.sha256)
else
 (cd fixture; sha256sum -b curl-8.{19..24}.0.tar.gz) >raw/archives.sha256
fi
