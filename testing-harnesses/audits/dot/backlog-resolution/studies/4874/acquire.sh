#!/usr/bin/env bash
set -euo pipefail
p="$1";mkdir -p "$p";cd "$p"
url=https://deb.debian.org/debian/pool/main/p/pgvector/postgresql-17-pgvector_0.8.0-1_amd64.deb
if ! test -f pgvector.deb;then curl --fail --location --max-time 90 --silent --show-error "$url" -o pgvector.deb;fi
printf '%s  %s\n' 6e8a457eb252617b66cf7b2908c736127eae43703fffec94492ac131ca921515 pgvector.deb | sha256sum -c -
dpkg-deb -x pgvector.deb root
test -f root/usr/lib/postgresql/17/lib/vector.so
dpkg-deb -f pgvector.deb Package Version Architecture
