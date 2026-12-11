#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p corpus
while read -r family version url;do
 file="corpus/$family-$version.tar.gz"
 if ! test -s "$file";then
   curl -fLsS --retry 1 --max-time 50 "$url" -o "$file.part"
   gzip -t "$file.part";mv "$file.part" "$file"
 fi
 sha256sum "$file"
done <<'URLS'
curl 8.20.0 https://curl.se/download/curl-8.20.0.tar.gz
curl 8.21.0 https://curl.se/download/curl-8.21.0.tar.gz
curl 8.22.0 https://curl.se/download/curl-8.22.0.tar.gz
curl 8.23.0 https://curl.se/download/curl-8.23.0.tar.gz
nginx 1.26.0 https://nginx.org/download/nginx-1.26.0.tar.gz
nginx 1.26.1 https://nginx.org/download/nginx-1.26.1.tar.gz
nginx 1.26.2 https://nginx.org/download/nginx-1.26.2.tar.gz
nginx 1.26.3 https://nginx.org/download/nginx-1.26.3.tar.gz
jq 1.7.1 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.7.1
jq 1.8.0 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.8.0
jq 1.8.1 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.8.1
jq 1.8.2 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.8.2
URLS
