#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
mkdir -p lr621/corpus
cd lr621/corpus
copy(){ local name="$1"; shift; [ -f "$name" ] || { curl -fsSL --connect-timeout 15 --max-time 120 --retry 2 "$1" -o "$name.tmp"; mv "$name.tmp" "$name"; }; }
copy nginx-1.28.3.tar.gz https://nginx.org/download/nginx-1.28.3.tar.gz
copy zstd-1.5.7.tar.gz https://github.com/facebook/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz
sha256sum -c "$root/ma2328/fixture.sha256"
cp "$root/ma2328/fixture.sha256" checks-2328.sha256
