#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")";mkdir -p corpus
while read -r f v u;do
  curl -fLsS --max-time 40 --retry 1 "$u" -o "corpus/$f-$v.tar.gz"
done <<'URLS'
curl 8.20.0 https://curl.se/download/curl-8.20.0.tar.gz
curl 8.21.0 https://curl.se/download/curl-8.21.0.tar.gz
nginx 1.26.0 https://nginx.org/download/nginx-1.26.0.tar.gz
nginx 1.26.1 https://nginx.org/download/nginx-1.26.1.tar.gz
jq 1.7.1 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.7.1
jq 1.8.0 https://codeload.github.com/jqlang/jq/tar.gz/refs/tags/jq-1.8.0
URLS
sha256sum -c corpus.sha256
