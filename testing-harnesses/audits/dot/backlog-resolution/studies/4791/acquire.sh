#!/usr/bin/env bash
set -euo pipefail
p="$1"; mkdir -p "$p"; cd "$p"
base=https://deb.debian.org/debian/pool/main/p/postgresql-17
fetch(){ local name="$1" digest="$2" out="$3";if ! test -f "$out";then curl --fail --location --max-time 90 --silent --show-error "$base/${name}_17.12-0%2Bdeb13u1_amd64.deb" -o "$out";fi;printf '%s  %s\n' "$digest" "$out"|sha256sum -c -;}
fetch postgresql-17 72443dcedfa0bdfa79dafdf414c18498b89929eeee1555e987c87154f3082fea server.deb
fetch postgresql-client-17 53466b127f3f6e95c7a30352db7fcdd3a03efbdcd005032b5047aa83 client.deb
mkdir -p root;dpkg-deb -x server.deb root;dpkg-deb -x client.deb root;root/usr/lib/postgresql/17/bin/postgres --version
