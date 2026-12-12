#!/usr/bin/env bash
# Restore the exact release inputs used in the DF81 measurements.
set -euo pipefail
[[ $# == 1 && ! -e "$1" ]] || { echo "usage: $0 NEW_CORPUS_DIRECTORY" >&2; exit 2; }
manifest="$(realpath "$(dirname "$0")/df81-release-fixtures.sha256")"
mkdir -- "$1"
cd -- "$1"
for v in 1.24.0 1.26.3 1.28.0 1.28.3; do
 curl -fsS --proto '=https' --max-time 60 "https://nginx.org/download/nginx-$v.tar.gz" -o "nginx-$v.tar.gz"
done
for v in 8.14.1 8.15.0 8.16.0 8.17.0; do
 curl -fsS --proto '=https' --max-time 60 "https://curl.se/download/curl-$v.tar.gz" -o "curl-$v.tar.gz"
done
for v in 1.5.4 1.5.5 1.5.6 1.5.7; do
 curl -fsS --proto '=https' --max-time 60 "https://codeload.github.com/meta/zstd/tar.gz/refs/tags/v$v" -o "zstd-$v.tar.gz"
done
sha256sum --strict --check "$manifest"
