#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=4 GOGC=100 GOMEMLIMIT=off
sha256sum -c access.sha256
bash georun.sh "$go"
./lr15-geometry.test -test.v -test.run '^TestLR15AccessAttribution$' -test.timeout=5m >raw/access.log
python3 access.py raw/access.log >access.tsv
