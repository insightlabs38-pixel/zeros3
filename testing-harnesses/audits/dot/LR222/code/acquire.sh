#!/bin/sh
set -eu
if [ "$#" != 1 ]; then echo "usage: sh acquire.sh NEW_OR_EXISTING_DOWNLOAD_DIRECTORY" >&2; exit 2; fi
here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
mkdir -p -- "$1"
cd -- "$1"
for ver in 5.4.8 5.4.9; do
  curl --proto '=https' --fail --silent --show-error --max-time 30 "https://www.lua.org/ftp/lua-$ver.tar.gz" -o "lua-$ver.tar.gz"
done
for ver in 1.28.2 1.28.3; do
  curl --proto '=https' --fail --silent --show-error --max-time 30 "https://nginx.org/download/nginx-$ver.tar.gz" -o "nginx-$ver.tar.gz"
done
sha256sum -c "$here/../evidence/acquisition.sha256"
