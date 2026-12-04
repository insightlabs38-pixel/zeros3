#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=4 GOGC=100 GOMEMLIMIT=off
sha256sum -c geometry.sha256
"$go" test -c -o lr15-geometry.test zeros3.go lr15_*_test.go >raw/geometry-build.log 2>&1
./lr15-geometry.test -test.v -test.run '^TestLR15SeedGeometry$' -test.timeout=4m >raw/geometry.log
python3 geometry.py raw/geometry.log >geometry.tsv
