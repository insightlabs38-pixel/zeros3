#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock
flock -w 1800 9
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
python3 lr451/geometry.py lr430/inputs/curl-8.14.1.tar.gz lr442/inputs/pingora-0.6.0.tar.gz ma1171/inputs/sqlite-autoconf-3550000.tar.gz
