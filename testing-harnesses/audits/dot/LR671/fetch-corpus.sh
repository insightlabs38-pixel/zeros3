#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p corpus
fetch(){
 local f="$1" url="$2" part
 [ ! -s "corpus/$f" ] || return 0
 part="$(mktemp "corpus/.download.XXXXXX")"
 if curl -fsSL --proto '=https' --max-time 30 --retry 1 --max-filesize $((20<<20)) "$url" -o "$part" && gzip -t "$part";then
  mv -- "$part" "corpus/$f"
 else
  rm -f -- "$part"; return 1
 fi
}
for v in 7.80.0 8.0.1 8.12.0 8.17.0; do fetch "curl-$v.tar.gz" "https://curl.se/download/curl-$v.tar.gz"; done
for v in 1.15.0 1.20.0 1.24.0 1.28.3; do fetch "nginx-$v.tar.gz" "https://nginx.org/download/nginx-$v.tar.gz"; done
for v in 1.3.8 1.4.5 1.5.2 1.5.7; do fetch "zstd-$v.tar.gz" "https://codeload.github.com/meta/zstd/tar.gz/refs/tags/v$v"; done
(cd corpus; sha256sum *.tar.gz) >source-sha256.txt.new
if [[ -f source-sha256.txt ]];then
 cmp source-sha256.txt source-sha256.txt.new; rm -f source-sha256.txt.new
else
 mv source-sha256.txt.new source-sha256.txt
fi
