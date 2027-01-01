#!/usr/bin/env bash
set -euo pipefail
mkdir -p "${1:?fixture dir}"
for v in 3.12.6 3.12.7 3.12.8; do
 curl -fLsS "https://www.python.org/ftp/python/$v/Python-$v.tar.xz" -o "$1/Python-$v.tar.xz"
done
