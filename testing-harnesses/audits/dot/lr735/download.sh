#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p fixture raw
fetch(){
  local path="$1" url="$2" tmp
  if [ ! -s "fixture/$path" ]; then
    tmp="$(mktemp "fixture/.${path}.XXXXXX")"
    curl -fsSL --connect-timeout 12 --max-time 60 --retry 1 "$url" -o "$tmp"
    gzip -t "$tmp"
    mv "$tmp" "fixture/$path"
  fi
  gzip -t "fixture/$path"
}
fetch curl-8.23.0.tar.gz https://curl.se/download/curl-8.23.0.tar.gz
fetch curl-8.24.0.tar.gz https://curl.se/download/curl-8.24.0.tar.gz
fetch cmake-4.3.5.tar.gz https://codeload.github.com/Kitware/CMake/tar.gz/refs/tags/v4.3.5
fetch cmake-4.3.6.tar.gz https://codeload.github.com/Kitware/CMake/tar.gz/refs/tags/v4.3.6
if [ -s raw/archives.sha256 ]; then
  (cd fixture; sha256sum -c ../raw/archives.sha256)
else
  (cd fixture; sha256sum -b curl-8.23.0.tar.gz curl-8.24.0.tar.gz cmake-4.3.5.tar.gz cmake-4.3.6.tar.gz) >raw/archives.sha256
fi
